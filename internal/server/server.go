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
	sqliteStorage          = "sqlite"
	readHeaderTimeout      = 5 * time.Second
)

var (
	errShutdownTimeout      = errors.New("shutdown timeout must be positive")
	errSQLitePathEmpty      = errors.New("sqlite path must not be empty")
	errServerNotInitialized = errors.New("server is not initialized")
	errUnsupportedStorage   = errors.New("unsupported storage")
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
		return Config{}, errShutdownTimeout
	}
	switch c.Storage {
	case DefaultStorage, sqliteStorage:
	default:
		return Config{}, fmt.Errorf(
			"%w %q (want memory or sqlite)",
			errUnsupportedStorage,
			c.Storage,
		)
	}
	if c.Storage == sqliteStorage && strings.TrimSpace(c.SQLitePath) == "" {
		return Config{}, errSQLitePathEmpty
	}

	return c, nil
}

// Server is a fully wired HTTP server and owns any SQLite database it opens.
type Server struct {
	HTTP *http.Server

	handler        http.Handler
	requestMu      sync.Mutex
	activeRequests int
	requestsDone   chan struct{}
	closing        bool
	closeOnce      sync.Once
	closeErr       error
	closeDB        func() error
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
	if cfg.Storage == sqliteStorage {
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

	srv := &Server{
		handler: mux,
		HTTP: &http.Server{
			Addr:              cfg.Addr,
			ReadHeaderTimeout: readHeaderTimeout,
		},
		requestsDone: closedRequestsChannel(),
		closeDB:      closeDB,
	}
	srv.HTTP.Handler = srv

	return srv, nil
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
	s.beginClosing()
	<-s.requestsDoneChannel()
	s.closeResources()

	return s.closeErr
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.requestMu.Lock()
	if s.closing {
		s.requestMu.Unlock()
		http.Error(w, "server is shutting down", http.StatusServiceUnavailable)

		return
	}
	if s.activeRequests == 0 {
		s.requestsDone = make(chan struct{})
	}
	s.activeRequests++
	s.requestMu.Unlock()
	defer s.finishRequest()
	s.handler.ServeHTTP(w, r)
}

// Run serves until ctx is canceled or serving fails, then gracefully shuts down.
func (s *Server) Run(ctx context.Context, shutdownTimeout time.Duration) error {
	if s == nil || s.HTTP == nil {
		return errServerNotInitialized
	}
	if shutdownTimeout <= 0 {
		shutdownTimeout = DefaultShutdownTimeout
	}
	if err := ctx.Err(); err != nil {
		return nil
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", s.HTTP.Addr)
	if err != nil {
		return err
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- s.HTTP.Serve(listener) }()

	var runErr error
	select {
	case <-ctx.Done():
		s.beginClosing()
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		runErr = s.HTTP.Shutdown(shutdownCtx)
		cancel()
	case err := <-serveErr:
		s.beginClosing()
		if !errors.Is(err, http.ErrServerClosed) {
			runErr = err
		}
	}
	if runErr != nil {
		if closeErr := s.HTTP.Close(); closeErr != nil {
			runErr = errors.Join(runErr, closeErr)
		}
		if closeErr, closed := s.closeWhenIdle(); closed && closeErr != nil {
			runErr = errors.Join(runErr, closeErr)
		}
		return runErr
	}
	if closeErr := s.Close(); runErr == nil {
		runErr = closeErr
	}

	return runErr
}

func (s *Server) beginClosing() {
	s.requestMu.Lock()
	s.closing = true
	s.requestMu.Unlock()
}

func (s *Server) finishRequest() {
	s.requestMu.Lock()
	defer s.requestMu.Unlock()

	s.activeRequests--
	if s.activeRequests == 0 {
		close(s.requestsDone)
	}
}

func (s *Server) requestsDoneChannel() <-chan struct{} {
	s.requestMu.Lock()
	defer s.requestMu.Unlock()

	return s.requestsDone
}

func (s *Server) closeResources() {
	s.closeOnce.Do(func() {
		if s.closeDB != nil {
			s.closeErr = s.closeDB()
		}
	})
}

func (s *Server) closeWhenIdle() (error, bool) {
	done := s.requestsDoneChannel()
	select {
	case <-done:
		s.closeResources()

		return s.closeErr, true
	default:
		go func() {
			<-done
			s.closeResources()
		}()

		return nil, false
	}
}

func closedRequestsChannel() chan struct{} {
	done := make(chan struct{})
	close(done)

	return done
}
