package servers

import (
	"context"
	"log/slog"

	"gopkg.in/telebot.v4"

	"github.com/Shteyd/disciplinebot/internal/bot/middlewares"
	"github.com/Shteyd/disciplinebot/internal/config"
	"github.com/Shteyd/disciplinebot/internal/di"
)

type TelegramBot struct {
	log *slog.Logger
	bot *telebot.Bot
}

func NewTelegramBot(cfg *config.Config, container *di.Container) *TelegramBot {
	// handlers := []telebot.HandlerFunc{}

	middlewares := []telebot.MiddlewareFunc{
		middlewares.NewPanic(container.Logger()),
		middlewares.NewWhitelist(cfg.Whitelist),
		middlewares.NewAutoRespond(),
		middlewares.NewErrorHandling(container.Logger(), container.Templater()),
		middlewares.NewPanic(container.Logger()),
	}

	bot := container.TGBot()

	bot.Use(middlewares...)

	return &TelegramBot{
		log: container.Logger(),
		bot: bot,
	}
}

func (b *TelegramBot) Start(_ context.Context) {
	go b.bot.Start()
	b.log.Debug("telegram bot started")
}

func (b *TelegramBot) Stop(_ context.Context) {
	b.bot.Stop()
	b.log.Debug("telegram bot stopped")
}
