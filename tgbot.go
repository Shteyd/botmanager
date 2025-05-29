package main

import (
	"fmt"
	"time"

	"gopkg.in/telebot.v4"
)

type TGBot struct {
	engine      *telebot.Bot
	ownerChatId int64
}

func newTgbot(cfg Config) *TGBot {
	bot, err := telebot.NewBot(telebot.Settings{
		Token:  cfg.TGBotToken,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		exit("failed to create bot", "err", err)
	}

	bot.Handle("/status", func(ctx telebot.Context) error {
		return ctx.Send("OK")
	})

	return &TGBot{
		engine:      bot,
		ownerChatId: cfg.TGBotOwnerId,
	}
}

func (bot *TGBot) Start() {
	bot.engine.Start()
}

func (bot *TGBot) Stop() {
	bot.engine.Stop()
}

func (bot *TGBot) SendMessage(msg string) error {
	_, err := bot.engine.Send(&telebot.User{ID: bot.ownerChatId}, msg)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}
