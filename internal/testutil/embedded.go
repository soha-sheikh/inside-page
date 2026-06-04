package testutil

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

const disableEmbeddedEnv = "IPD_DISABLE_EMBEDDED_POSTGRES"

var (
	embMu      sync.Mutex
	embReady   bool
	embDSN     string
	embInitErr error
)

func startEmbeddedPostgres(t *testing.T) string {
	t.Helper()
	if os.Getenv(disableEmbeddedEnv) == "1" {
		t.Skip("embedded postgres disabled for this test")
	}

	embMu.Lock()
	defer embMu.Unlock()

	if embReady {
		if embInitErr != nil {
			t.Fatalf("embedded postgres: %v", embInitErr)
		}
		return embDSN
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		embInitErr = err
		embReady = true
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	runtimeDir, err := os.MkdirTemp("", "ipd-embedded-runtime-*")
	if err != nil {
		embInitErr = err
		embReady = true
		t.Fatalf("mkdir temp: %v", err)
	}
	dataDir := filepath.Join(runtimeDir, "pgdata")

	cfg := embeddedpostgres.DefaultConfig().
		Logger(io.Discard).
		RuntimePath(runtimeDir).
		DataPath(dataDir).
		Port(uint32(port)).
		Username("ipd").
		Password("ipd").
		Database("ipd").
		StartTimeout(120 * time.Second)

	db := embeddedpostgres.NewDatabase(cfg)
	if err := db.Start(); err != nil {
		embInitErr = err
		embReady = true
		t.Fatalf("embedded postgres: %v", err)
	}

	embDSN = fmt.Sprintf("postgres://ipd:ipd@127.0.0.1:%d/ipd?sslmode=disable", port)
	embReady = true
	return embDSN
}
