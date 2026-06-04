package httpapi

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

const ginKeyHospitalRBACPerms = "hospitalRBACPermSet"

func hospitalRBACPermSet(c *gin.Context) (map[string]struct{}, bool) {
	v, ok := c.Get(ginKeyHospitalRBACPerms)
	if !ok {
		return nil, false
	}
	m, ok := v.(map[string]struct{})
	return m, ok
}

func hospitalIDFromV1Path(path string) (uuid.UUID, bool) {
	const pfx = "/v1/hospitals/"
	if !strings.HasPrefix(path, pfx) {
		return uuid.Nil, false
	}
	rest := strings.TrimPrefix(path, pfx)
	if rest == "" {
		return uuid.Nil, false
	}
	i := strings.IndexByte(rest, '/')
	idStr := rest
	if i >= 0 {
		idStr = rest[:i]
	}
	idStr = strings.TrimSpace(idStr)
	if len(idStr) != 36 {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func hospitalRBACMiddleware(platform *store.PlatformStore) gin.HandlerFunc {
	if platform == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		hid, ok := hospitalIDFromV1Path(c.Request.URL.Path)
		if !ok {
			c.Next()
			return
		}
		t, err := tenant.FromContext(c.Request.Context())
		if err != nil {
			c.Set(ginKeyHospitalRBACPerms, map[string]struct{}{})
			c.Next()
			return
		}
		uid, ok := platformAuthUserID(c)
		if !ok {
			c.Set(ginKeyHospitalRBACPerms, map[string]struct{}{})
			c.Next()
			return
		}
		keys, err := platform.UserHospitalRBACPermissionKeys(c.Request.Context(), t.ID, hid, uid)
		if err != nil {
			c.Set(ginKeyHospitalRBACPerms, map[string]struct{}{})
			c.Next()
			return
		}
		m := make(map[string]struct{}, len(keys))
		for _, k := range keys {
			m[k] = struct{}{}
		}
		c.Set(ginKeyHospitalRBACPerms, m)
		c.Next()
	}
}
