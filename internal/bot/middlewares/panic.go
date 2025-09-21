package middlewares

import (
	"log/slog"

	"gopkg.in/telebot.v4"
)

func NewPanic(log *slog.Logger) telebot.MiddlewareFunc {
	return func(next telebot.HandlerFunc) telebot.HandlerFunc {
		return func(ctx telebot.Context) error {
			defer func() {
				if p := recover(); p != nil {
					log.Error("received panic", "err", p)
				}
			}()

			return next(ctx)
		}
	}
}
