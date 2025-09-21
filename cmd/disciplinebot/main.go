package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"time"

	"github.com/Shteyd/disciplinebot/internal/config"
	"github.com/Shteyd/disciplinebot/internal/di"
	"github.com/Shteyd/disciplinebot/internal/lib/database"
	"github.com/Shteyd/disciplinebot/internal/lib/moduler"
	"github.com/Shteyd/disciplinebot/internal/servers"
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

	bot := servers.NewTelegramBot(cfg, container)
	cron := servers.NewCron(container)

	modules := moduler.New(bot, cron)

	<-ctx.Done()

	stopCtx, stopCancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer stopCancel()

	modules.Stop(stopCtx)
	container.Close()
}
