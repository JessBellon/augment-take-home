// Package server wires storage, application services, and the Connect HTTP transport.
package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	connectrpc "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/JessBellon/augment-funds/gen/go/augment/funds/v1/fundsv1connect"
	"github.com/JessBellon/augment-funds/internal/app"
	"github.com/JessBellon/augment-funds/internal/domain"
	"github.com/JessBellon/augment-funds/internal/storage/memory"
	sqlitestore "github.com/JessBellon/augment-funds/internal/storage/sqlite"
	transport "github.com/JessBellon/augment-funds/internal/transport/connect"
)

const (
	DefaultAddr            = ":8080"
	DefaultStorage         = "memory"
	DefaultSQLitePath      = "funds.db"
	DefaultShutdownTimeout = 10 * time.Second
)

// Config controls server startup.
type Config struct {
	Addr            string
	Storage         string
	SQLitePath      string
	ShutdownTimeout time.Duration
}

// DefaultConfig returns the configuration used by the command when no flags are supplied.
func DefaultConfig() Config {
	return Config{
		Addr:            DefaultAddr,
		Storage:         DefaultStorage,
		SQLitePath:      DefaultSQLitePath,
		ShutdownTimeout: DefaultShutdownTimeout,
	}
}

// Validate applies defaults and validates the server configuration.
func (c Config) Validate() (Config, error) {
	defaults := DefaultConfig()
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = defaults.Addr
	}
	c.Storage = strings.ToLower(strings.TrimSpace(c.Storage))
	if c.Storage == "" {
		c.Storage = defaults.Storage
	}
	if c.SQLitePath == "" {
		c.SQLitePath = defaults.SQLitePath
	}
	if c.ShutdownTimeout == 0 {
		c.ShutdownTimeout = defaults.ShutdownTimeout
	}
	if c.ShutdownTimeout < 0 {
		return Config{}, errors.New("shutdown timeout must be positive")
	}
	switch c.Storage {
	case "memory", "sqlite":
	default:
		return Config{}, fmt.Errorf("unsupported storage %q (want memory or sqlite)", c.Storage)
	}
	if c.Storage == "sqlite" && strings.TrimSpace(c.SQLitePath) == "" {
		return Config{}, errors.New("sqlite path must not be empty")
	}
	return c, nil
}

// Server is a fully wired HTTP server and owns any SQLite database it opens.
type Server struct {
	HTTP *http.Server

	closeOnce sync.Once
	closeErr  error
	closeDB   func() error
}

// New constructs a Connect HTTP server without starting it.
func New(cfg Config) (*Server, error) {
	cfg, err := cfg.Validate()
	if err != nil {
		return nil, err
	}

	var funds domain.FundRepository = memory.NewFundStore()
	var transfers domain.TransferRepository = memory.NewTransferStore()
	var closeDB func() error
	if cfg.Storage == "sqlite" {
		db, err := sqlitestore.Open(cfg.SQLitePath)
		if err != nil {
			return nil, err
		}
		funds = sqlitestore.NewFundStore(db)
		transfers = sqlitestore.NewTransferStore(db)
		closeDB = db.Close
	}

	service := app.NewService(funds, transfers)
	connectServer := connectrpc.NewServer()
	fundsv1connect.RegisterFundServiceHandler(
		connectServer,
		transport.NewFundServiceHandler(service),
	)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, connectServer)

	return &Server{
		HTTP: &http.Server{
			Addr:              cfg.Addr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		},
		closeDB: closeDB,
	}, nil
}

// NewServer is an explicit alias for New.
func NewServer(cfg Config) (*Server, error) {
	return New(cfg)
}

// Close releases resources owned by the server. It is safe to call repeatedly.
func (s *Server) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		if s.closeDB != nil {
			s.closeErr = s.closeDB()
		}
	})
	return s.closeErr
}

// Run serves until ctx is canceled or serving fails, then gracefully shuts down.
func (s *Server) Run(ctx context.Context, shutdownTimeout time.Duration) error {
	if s == nil || s.HTTP == nil {
		return errors.New("server is not initialized")
	}
	if shutdownTimeout <= 0 {
		shutdownTimeout = DefaultShutdownTimeout
	}
	listener, err := net.Listen("tcp", s.HTTP.Addr)
	if err != nil {
		return err
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- s.HTTP.Serve(listener) }()

	var runErr error
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		runErr = s.HTTP.Shutdown(shutdownCtx)
		cancel()
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			runErr = err
		}
	}
	if closeErr := s.Close(); runErr == nil {
		runErr = closeErr
	}
	return runErr
}
