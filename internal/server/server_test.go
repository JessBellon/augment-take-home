package server_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/JessBellon/augment-funds/internal/server"
	"github.com/stretchr/testify/require"
)

func TestConfigValidateDefaultsAndStorage(t *testing.T) {
	t.Parallel()

	cfg, err := (server.Config{}).Validate()
	if err != nil {
		t.Fatal(err)
	}
	if cfg != server.DefaultConfig() {
		t.Fatalf("got %#v, want %#v", cfg, server.DefaultConfig())
	}

	cfg, err = (server.Config{Storage: " SQLITE ", SQLitePath: "funds.db"}).Validate()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Storage != "sqlite" {
		t.Fatalf("storage = %q, want sqlite", cfg.Storage)
	}
}

func TestConfigValidateRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	for _, cfg := range []server.Config{
		{Storage: "postgres"},
		{Storage: "sqlite", SQLitePath: " "},
		{ShutdownTimeout: -time.Second},
	} {
		if _, err := cfg.Validate(); err == nil {
			t.Errorf("Validate(%#v) succeeded, want error", cfg)
		}
	}
}

func TestNewMemoryServer(t *testing.T) {
	t.Parallel()

	srv, err := server.New(server.Config{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	if srv.HTTP == nil || srv.HTTP.Handler == nil {
		t.Fatal("server has no HTTP handler")
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestNewSQLiteServerOwnsDatabase(t *testing.T) {
	t.Parallel()

	srv, err := server.New(server.Config{
		Storage:    "sqlite",
		SQLitePath: filepath.Join(t.TempDir(), "funds.db"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRunStopsOnContextCancellation(t *testing.T) {
	t.Parallel()

	srv, err := server.New(server.Config{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := srv.Run(ctx, time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestRunDoesNotListenWithCanceledContext(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { require.NoError(t, listener.Close()) })

	srv, err := server.New(server.Config{Addr: listener.Addr().String()})
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, srv.Close())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := srv.Run(ctx, time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestHandlerRejectsUnknownRoute(t *testing.T) {
	t.Parallel()

	srv, err := server.New(server.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { require.NoError(t, srv.Close()) })
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "/unknown", nil)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	srv.HTTP.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
