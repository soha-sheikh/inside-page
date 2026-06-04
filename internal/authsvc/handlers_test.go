package authsvc

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type fakeRow struct {
	id        uuid.UUID
	email     string
	hash      string
	role      string
	deleted   bool
	createdAt time.Time
	updatedAt time.Time
}

type fakeStore struct {
	byEmail        map[string]*fakeRow
	refreshByToken map[string]uuid.UUID // opaque refresh -> user id (tests only)
}

func (f *fakeStore) revokeFakeRefreshForUser(uid uuid.UUID) {
	if f.refreshByToken == nil {
		return
	}
	for k, v := range f.refreshByToken {
		if v == uid {
			delete(f.refreshByToken, k)
		}
	}
}

func (f *fakeStore) CreateRefreshSession(ctx context.Context, userID uuid.UUID) (plaintext string, expiresAt time.Time, err error) {
	if f.refreshByToken == nil {
		f.refreshByToken = map[string]uuid.UUID{}
	}
	plaintext = "rt-" + uuid.New().String()
	f.refreshByToken[plaintext] = userID
	return plaintext, time.Now().UTC().Add(24 * time.Hour), nil
}

func (f *fakeStore) RotateRefreshSession(ctx context.Context, plaintext string) (uuid.UUID, string, string, time.Time, error) {
	if f.refreshByToken == nil {
		return uuid.Nil, "", "", time.Time{}, ErrInvalidRefreshToken
	}
	uid, ok := f.refreshByToken[plaintext]
	if !ok {
		return uuid.Nil, "", "", time.Time{}, ErrInvalidRefreshToken
	}
	delete(f.refreshByToken, plaintext)
	r := f.rowByID(uid)
	if r == nil {
		return uuid.Nil, "", "", time.Time{}, ErrInvalidRefreshToken
	}
	role := r.role
	if role == "" {
		role = "user"
	}
	newPlain := "rt-" + uuid.New().String()
	f.refreshByToken[newPlain] = uid
	return uid, role, newPlain, time.Now().UTC().Add(24 * time.Hour), nil
}

func (f *fakeStore) RevokeAllRefreshSessions(ctx context.Context, userID uuid.UUID) error {
	f.revokeFakeRefreshForUser(userID)
	return nil
}

func (f *fakeStore) RevokeRefreshSession(ctx context.Context, plaintext string) error {
	if f.refreshByToken == nil {
		return ErrInvalidRefreshToken
	}
	if _, ok := f.refreshByToken[plaintext]; !ok {
		return ErrInvalidRefreshToken
	}
	delete(f.refreshByToken, plaintext)
	return nil
}

func (f *fakeStore) rowByID(id uuid.UUID) *fakeRow {
	for _, r := range f.byEmail {
		if r != nil && r.id == id && !r.deleted {
			return r
		}
	}
	return nil
}

func (f *fakeStore) CreateUser(ctx context.Context, email, passwordHash string) (uuid.UUID, error) {
	return f.CreateUserWithRole(ctx, email, passwordHash, "user")
}

func (f *fakeStore) CreateUserWithRole(ctx context.Context, email, passwordHash, role string) (uuid.UUID, error) {
	if f.byEmail == nil {
		f.byEmail = map[string]*fakeRow{}
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if _, ok := f.byEmail[email]; ok {
		return uuid.Nil, ErrDuplicateEmail
	}
	if _, err := normalizePlatformRole(role); err != nil {
		return uuid.Nil, err
	}
	r, _ := normalizePlatformRole(role)
	now := time.Now().UTC()
	id := uuid.New()
	f.byEmail[email] = &fakeRow{id: id, email: email, hash: passwordHash, role: r, deleted: false, createdAt: now, updatedAt: now}
	return id, nil
}

func (f *fakeStore) UserByEmail(ctx context.Context, email string) (uuid.UUID, string, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	r, ok := f.byEmail[email]
	if !ok || r.deleted {
		return uuid.Nil, "", "", ErrInvalidCredentials
	}
	role := r.role
	if role == "" {
		role = "user"
	}
	return r.id, r.hash, role, nil
}

func fakeTupleLess(r *fakeRow, after UserListCursor) bool {
	if r.createdAt.Before(after.CreatedAt) {
		return true
	}
	if r.createdAt.After(after.CreatedAt) {
		return false
	}
	return r.id.String() < after.ID.String()
}

func (f *fakeStore) ListUsers(ctx context.Context, limit int, after *UserListCursor, emailSearch string) ([]AuthUserPublic, bool, error) {
	emailSearch = strings.ToLower(strings.TrimSpace(emailSearch))
	var rows []*fakeRow
	for _, r := range f.byEmail {
		if r != nil && !r.deleted {
			if emailSearch != "" && !strings.Contains(strings.ToLower(r.email), emailSearch) {
				continue
			}
			rows = append(rows, r)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].createdAt.Equal(rows[j].createdAt) {
			return rows[i].id.String() > rows[j].id.String()
		}
		return rows[i].createdAt.After(rows[j].createdAt)
	})
	var out []AuthUserPublic
	for _, r := range rows {
		if after != nil && !fakeTupleLess(r, *after) {
			continue
		}
		role := r.role
		if role == "" {
			role = "user"
		}
		out = append(out, AuthUserPublic{ID: r.id, Email: r.email, Role: role, CreatedAt: r.createdAt, UpdatedAt: r.updatedAt})
		if len(out) > limit {
			break
		}
	}
	hasMore := len(out) > limit
	if hasMore {
		out = out[:limit]
	}
	return out, hasMore, nil
}

func (f *fakeStore) UserByID(ctx context.Context, id uuid.UUID) (AuthUserPublic, error) {
	r := f.rowByID(id)
	if r == nil {
		return AuthUserPublic{}, ErrUserNotFound
	}
	role := r.role
	if role == "" {
		role = "user"
	}
	return AuthUserPublic{ID: r.id, Email: r.email, Role: role, CreatedAt: r.createdAt, UpdatedAt: r.updatedAt}, nil
}

func (f *fakeStore) UpdateUser(ctx context.Context, id uuid.UUID, email *string, passwordHash *string) error {
	r := f.rowByID(id)
	if r == nil {
		return ErrUserNotFound
	}
	if email != nil {
		newE := strings.ToLower(strings.TrimSpace(*email))
		for _, other := range f.byEmail {
			if other != nil && !other.deleted && other.id != id && strings.EqualFold(other.email, newE) {
				return ErrDuplicateEmail
			}
		}
		delete(f.byEmail, r.email)
		r.email = newE
		f.byEmail[newE] = r
	}
	if passwordHash != nil {
		r.hash = *passwordHash
		f.revokeFakeRefreshForUser(id)
	}
	r.updatedAt = time.Now().UTC()
	return nil
}

func (f *fakeStore) UpdateUserRole(ctx context.Context, id uuid.UUID, role string) error {
	rn, err := normalizePlatformRole(role)
	if err != nil {
		return err
	}
	r := f.rowByID(id)
	if r == nil {
		return ErrUserNotFound
	}
	r.role = rn
	r.updatedAt = time.Now().UTC()
	f.revokeFakeRefreshForUser(id)
	return nil
}

func (f *fakeStore) SoftDeleteUser(ctx context.Context, id uuid.UUID) error {
	r := f.rowByID(id)
	if r == nil {
		return ErrUserNotFound
	}
	r.deleted = true
	r.updatedAt = time.Now().UTC()
	f.revokeFakeRefreshForUser(id)
	return nil
}

func (f *fakeStore) HardDeleteUser(ctx context.Context, id uuid.UUID) error {
	for k, r := range f.byEmail {
		if r != nil && r.id == id {
			delete(f.byEmail, k)
			return nil
		}
	}
	return ErrUserNotFound
}

func (f *fakeStore) AnonymizeForGDPR(ctx context.Context, id uuid.UUID, newPasswordHash string) error {
	r := f.rowByID(id)
	if r == nil {
		return ErrUserNotFound
	}
	delete(f.byEmail, r.email)
	r.email = "erased-" + id.String() + "@erased.invalid"
	r.hash = newPasswordHash
	r.deleted = true
	r.updatedAt = time.Now().UTC()
	f.byEmail[r.email] = r
	f.revokeFakeRefreshForUser(id)
	return nil
}

type noopPublisher struct{}

func (noopPublisher) Publish(ctx context.Context, key, value []byte) error { return nil }

func TestRegisterLogin_handlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := []byte("0123456789abcdef0123456789abcdef")
	fs := &fakeStore{}
	h := NewEngine(fs, secret, nil, noopPublisher{}, nil, nil)

	body := `{"email":"User@Example.com","password":"hunter222"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var tok AuthTokenResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&tok))
	require.NotEmpty(t, tok.AccessToken)
	require.NotEmpty(t, tok.RefreshToken)

	wRefresh := httptest.NewRecorder()
	reqRefresh := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(`{"refresh_token":"`+tok.RefreshToken+`"}`))
	reqRefresh.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(wRefresh, reqRefresh)
	require.Equal(t, http.StatusOK, wRefresh.Code)
	var tok2 AuthTokenResponse
	require.NoError(t, json.NewDecoder(wRefresh.Body).Decode(&tok2))
	require.NotEmpty(t, tok2.AccessToken)
	require.NotEmpty(t, tok2.RefreshToken)
	require.NotEqual(t, tok.RefreshToken, tok2.RefreshToken)

	wOut := httptest.NewRecorder()
	reqOut := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", nil)
	reqOut.Header.Set("Authorization", "Bearer "+tok2.AccessToken)
	h.ServeHTTP(wOut, reqOut)
	require.Equal(t, http.StatusNoContent, wOut.Code)

	wBadRefresh := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(`{"refresh_token":"`+tok2.RefreshToken+`"}`))
	reqBad.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(wBadRefresh, reqBad)
	require.Equal(t, http.StatusUnauthorized, wBadRefresh.Code)

	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)

	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPost, "/v1/auth/register", bytes.NewReader([]byte(body)))
	req3.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusConflict, w3.Code)
}

func TestLogin_wrongPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := []byte("0123456789abcdef0123456789abcdef")
	hash, err := bcrypt.GenerateFromPassword([]byte("right-pass-9"), bcrypt.MinCost)
	require.NoError(t, err)
	fs := &fakeStore{byEmail: map[string]*fakeRow{
		"user@example.com": {id: uuid.New(), email: "user@example.com", hash: string(hash), role: "user", createdAt: time.Now(), updatedAt: time.Now()},
	}}
	h := NewEngine(fs, secret, nil, nil, nil, nil)

	body := `{"email":"user@example.com","password":"wrong-pass-9"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogout_refreshTokenBodyOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := []byte("0123456789abcdef0123456789abcdef")
	fs := &fakeStore{}
	h := NewEngine(fs, secret, nil, noopPublisher{}, nil, nil)

	body := `{"email":"solo@example.com","password":"hunter222"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var tok AuthTokenResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&tok))

	wOut := httptest.NewRecorder()
	reqOut := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", strings.NewReader(`{"refresh_token":"`+tok.RefreshToken+`"}`))
	reqOut.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(wOut, reqOut)
	require.Equal(t, http.StatusNoContent, wOut.Code)

	wBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(`{"refresh_token":"`+tok.RefreshToken+`"}`))
	reqBad.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(wBad, reqBad)
	require.Equal(t, http.StatusUnauthorized, wBad.Code)
}

func TestMe_requiresBearer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := []byte("0123456789abcdef0123456789abcdef")
	h := NewEngine(&fakeStore{}, secret, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/me", nil)
	h.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}
