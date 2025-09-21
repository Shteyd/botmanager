package clients

import (
	"context"
	"fmt"

	"gopkg.in/telebot.v4"
)

type TelegramClient struct {
	tgbot *telebot.Bot
}

func NewTelegramClient(tgbot *telebot.Bot) *TelegramClient {
	return &TelegramClient{
		tgbot: tgbot,
	}
}

func (c *TelegramClient) SendMessage(ctx context.Context, userID int64, message string) error {
	_, err := c.tgbot.Send(&telebot.User{ID: userID}, message)
	if err != nil {
		return fmt.Errorf("tgbot.Send: %w", err)
	}

	return nil
}
