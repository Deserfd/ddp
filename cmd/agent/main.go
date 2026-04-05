package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Deserfd/ddp/internal/cli"
	"github.com/Deserfd/ddp/internal/config"
	"github.com/Deserfd/ddp/internal/honeytoken"
	"github.com/Deserfd/ddp/internal/logger"
	"github.com/Deserfd/ddp/internal/service"
	"github.com/Deserfd/ddp/internal/storage"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()
	if err := config.EnsureRuntimePaths(cfg); err != nil {
		return fmt.Errorf("prepare runtime directories: %w", err)
	}

	repo, err := storage.NewRepository(cfg.DBPath)
	if err != nil {
		return err
	}
	defer repo.Close()

	app := cli.New(
		service.New(
			repo,
			logger.NewActivationLogger(cfg.LogPath),
			honeytoken.NewManager(cfg),
		),
		os.Stdout,
		os.Stderr,
	)

	return app.Run(context.Background(), os.Args[1:])
}
