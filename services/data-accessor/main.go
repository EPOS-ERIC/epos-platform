package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/EPOS-ERIC/epos-platform/packages/go/logging"
	"github.com/EPOS-ERIC/epos-platform/packages/go/observability"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/config"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/db"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/server"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/upstream"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Printf("data-accessor version %s\n", version)
		return
	}
	log := logging.New("data-accessor").With("service", "data-accessor")
	if err := run(log); err != nil {
		log.Error("data-accessor stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	otelShutdown, err := observability.Start(ctx, observability.Config{})
	if err != nil {
		return fmt.Errorf("setup observability: %w", err)
	}
	defer func() {
		if err := otelShutdown(context.Background()); err != nil {
			log.Error("otel shutdown failed", "error", err)
		}
	}()

	database, err := db.Open(ctx, log, cfg)
	if err != nil {
		return fmt.Errorf("open data-accessor database: %w", err)
	}
	defer database.Close()

	log.Info("starting data-accessor gRPC server", "port", cfg.ServerPort, "header_timeout", cfg.HTTPTimeout.String(), "version", version)
	if err := server.Run(ctx, cfg, log, database.Retrievals, upstream.NewClient(cfg.HTTPTimeout), database.Ping); err != nil {
		return fmt.Errorf("run data-accessor gRPC server: %w", err)
	}
	return nil
}
