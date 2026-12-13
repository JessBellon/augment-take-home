package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/JessBellon/augment-funds/internal/server"
)

func main() {
	cfg := server.DefaultConfig()
	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP listen address")
	flag.StringVar(&cfg.Storage, "storage", cfg.Storage, "storage backend (memory or sqlite)")
	flag.StringVar(&cfg.SQLitePath, "sqlite-path", cfg.SQLitePath, "SQLite database path")
	flag.DurationVar(
		&cfg.ShutdownTimeout,
		"shutdown-timeout",
		cfg.ShutdownTimeout,
		"graceful shutdown timeout",
	)
	flag.Parse()

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("configure server: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := srv.Run(ctx, cfg.ShutdownTimeout); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
