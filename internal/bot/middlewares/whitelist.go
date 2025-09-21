package middlewares

import (
	"gopkg.in/telebot.v4"
)

func NewWhitelist(whitelistUserIDs []int64) telebot.MiddlewareFunc {
	whitelist := make(map[int64]struct{}, len(whitelistUserIDs))
	for _, userID := range whitelistUserIDs {
		whitelist[userID] = struct{}{}
	}

	return func(next telebot.HandlerFunc) telebot.HandlerFunc {
		return func(ctx telebot.Context) error {
			_, ok := whitelist[ctx.Sender().ID]
			if !ok {
				return nil
			}

			return next(ctx)
		}
	}
}
