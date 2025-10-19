package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"time"

	"github.com/Shteyd/botmanager/internal/config"
	"github.com/Shteyd/botmanager/internal/di"

	"github.com/Shteyd/botmanager/internal/lib/database"
	"github.com/Shteyd/botmanager/internal/lib/moduler"
	"github.com/Shteyd/botmanager/internal/servers"
)

const (
	defaultTimeout = 10 * time.Second
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	container := di.NewContainer(cfg)

	migrator, err := database.NewMigrator(database.WithPGXPool(container.DB()))
	if err != nil {
		container.Fatal("failed to create migrator", "error", err)
	}

	migCtx, migCancel := context.WithTimeout(ctx, defaultTimeout)
	defer migCancel()

	if err := migrator.Up(migCtx); err != nil {
		container.Fatal("failed to migrate database", "error", err)
	}

	modules := moduler.New(
		servers.NewTelegramBot(cfg, container),
		servers.NewCron(container),
	)
	modules.Start(context.Background())

	<-ctx.Done()

	stopCtx, stopCancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer stopCancel()

	modules.Stop(stopCtx)
	container.Close()
}
