package di

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
	"gopkg.in/telebot.v4"

	"github.com/Shteyd/disciplinebot/internal/infra/caches"
	"github.com/Shteyd/disciplinebot/internal/infra/clients"
	"github.com/Shteyd/disciplinebot/internal/infra/crons"
	"github.com/Shteyd/disciplinebot/internal/infra/repositories"
	"github.com/Shteyd/disciplinebot/internal/infra/templater"
	"github.com/Shteyd/disciplinebot/internal/lib/database"
)

// Infra
func (c *Container) DB() *pgxpool.Pool {
	if c.db != nil {
		return c.db
	}

	db, err := database.NewConnection(c.cfg.DB)
	if err != nil {
		c.Fatal("failed to connect to database", "err", err)
	}
	c.AddCloser(func() error {
		db.Close()
		return nil
	})

	c.db = db
	return c.db
}

func (c *Container) TGBot() *telebot.Bot {
	if c.tgbot != nil {
		return c.tgbot
	}

	bot, err := telebot.NewBot(telebot.Settings{
		Token:  c.cfg.Telegram.Token,
		Poller: &telebot.LongPoller{Timeout: c.cfg.Telegram.Timeout},
	})
	if err != nil {
		c.Fatal("failed to create bot", "err", err)
	}
	c.AddCloser(func() error {
		_, err := bot.Close()
		return err
	})

	c.tgbot = bot
	return c.tgbot
}

func (c *Container) Cron() *cron.Cron {
	if c.cron != nil {
		return c.cron
	}

	c.cron = cron.New(cron.WithLocation(c.Location()))
	return c.cron
}

// Caches
func (c *Container) ReminderCache() *caches.ReminderCache {
	if c.reminderCache != nil {
		return c.reminderCache
	}

	c.reminderCache = caches.NewReminderCache()
	return c.reminderCache
}

// Clients
func (c *Container) TGClient() *clients.TelegramClient {
	if c.tgClient != nil {
		return c.tgClient
	}

	c.tgClient = clients.NewTelegramClient(c.TGBot())
	return c.tgClient
}

// Crons
func (c *Container) CronClient() *crons.Cron {
	if c.cronClient != nil {
		return c.cronClient
	}

	c.cronClient = crons.NewCron(c.Logger(), c.Cron())
	return c.cronClient
}

// Repositories
func (c *Container) ReminderRepository() *repositories.ReminderRepository {
	if c.reminderRepository != nil {
		return c.reminderRepository
	}

	c.reminderRepository = repositories.NewReminderRepository(c.DB())
	return c.reminderRepository
}

// Templaters
func (c *Container) Templater() *templater.Templater {
	if c.templater != nil {
		return c.templater
	}

	tmpl, err := templater.NewTemplater()
	if err != nil {
		c.Fatal("failed to create templater", "err", err)
	}

	c.templater = tmpl
	return c.templater
}
