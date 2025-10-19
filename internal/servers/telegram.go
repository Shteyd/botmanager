package servers

import (
	"context"

	"gopkg.in/telebot.v4"

	commands "github.com/Shteyd/botmanager/internal/bot"
	"github.com/Shteyd/botmanager/internal/bot/middlewares"
	"github.com/Shteyd/botmanager/internal/config"
	"github.com/Shteyd/botmanager/internal/di"
)

type handlerRegister interface {
	RegisterCommands(bot *telebot.Bot)
}

type TelegramBot struct {
	bot       *telebot.Bot
	container *di.Container
}

func NewTelegramBot(cfg *config.Config, container *di.Container) *TelegramBot {
	handlers := []handlerRegister{
		commands.NewCommandsHandler(container.ReminderService(), container.Templater()),
	}

	middlewares := []telebot.MiddlewareFunc{
		middlewares.NewPanic(container.Logger()),
		middlewares.NewWhitelist(cfg.Whitelist),
		middlewares.NewAutoRespond(),
		middlewares.NewErrorHandling(container.Logger(), container.Templater()),
		middlewares.NewPanic(container.Logger()),
	}

	bot := container.TGBot()
	bot.Use(middlewares...)

	for _, h := range handlers {
		h.RegisterCommands(bot)
	}

	return &TelegramBot{
		bot:       bot,
		container: container,
	}
}

func (b *TelegramBot) Start(_ context.Context) {
	go b.bot.Start()
	b.container.Logger().Debug("telegram bot started")
}

func (b *TelegramBot) Enabled() bool {
	return b.container.Config().Telegram.Enabled
}

func (b *TelegramBot) Stop(_ context.Context) {
	b.bot.Stop()
	b.container.Logger().Debug("telegram bot stopped")
}
