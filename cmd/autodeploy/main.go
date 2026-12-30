package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/eOzkahq/AutoDeploy/internal/config"
	"github.com/eOzkahq/AutoDeploy/internal/security"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	logger := security.NewJSONLogger(os.Stdout, cfg.LogLevel, security.NewRedactor())
	logger.Info("autodeploy control plane starting",
		"listen_addr", cfg.ListenAddr,
		"db_driver", cfg.DBDriver,
		"work_dir", cfg.WorkDir,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	logger.Info("autodeploy control plane shutting down")
}
