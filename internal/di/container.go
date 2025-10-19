package di

import (
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
	"gopkg.in/telebot.v4"

	"github.com/Shteyd/botmanager/internal/app"
	"github.com/Shteyd/botmanager/internal/config"
	"github.com/Shteyd/botmanager/internal/infra/caches"
	"github.com/Shteyd/botmanager/internal/infra/clients"
	"github.com/Shteyd/botmanager/internal/infra/crons"
	"github.com/Shteyd/botmanager/internal/infra/repositories"
	"github.com/Shteyd/botmanager/internal/infra/templater"
)

type Closer func() error

type Container struct {
	// Configuration
	cfg      *config.Config
	location *time.Location

	// Sources
	log   *slog.Logger
	db    *pgxpool.Pool
	cron  *cron.Cron
	tgbot *telebot.Bot

	// Infrastructure
	reminderCache *caches.ReminderCache
	tgClient      *clients.TelegramClient
	cronClient    *crons.Cron
	templater     *templater.Templater

	// Repositories
	reminderRepository *repositories.ReminderRepository

	// Services
	reminderService *app.ReminderService

	// Closers
	closers []Closer
}

func NewContainer(cfg *config.Config) *Container {
	cnt := &Container{cfg: cfg}

	location, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		cnt.Fatal("failed to load location", "err", err, "timezone", cfg.Timezone)
	}

	cnt.location = location
	return cnt
}

func (c *Container) Config() *config.Config {
	return c.cfg
}

func (c *Container) AddCloser(fn Closer) {
	c.closers = append(c.closers, fn)
}

func (c *Container) Close() {
	for _, closer := range c.closers {
		if err := closer(); err != nil {
			c.Logger().Error("failed to close", "err", err)
		}
	}
}

func (c *Container) Logger() *slog.Logger {
	if c.log != nil {
		return c.log
	}

	c.log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	return c.log
}

func (c *Container) Location() *time.Location {
	if c.location != nil {
		return c.location
	}

	location, err := time.LoadLocation(c.cfg.Timezone)
	if err != nil {
		c.Fatal("failed to load location", "error", err, "timezone", c.cfg.Timezone)
	}

	c.location = location
	return c.location
}

func (c *Container) Fatal(msg string, args ...any) {
	c.Logger().Error(msg, args...)
	c.Close()
	os.Exit(1)
}
