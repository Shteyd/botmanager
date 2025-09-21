package middlewares

import "gopkg.in/telebot.v4"

func NewAutoRespond() telebot.MiddlewareFunc {
	return func(next telebot.HandlerFunc) telebot.HandlerFunc {
		return func(ctx telebot.Context) error {
			if ctx.Callback() != nil {
				defer ctx.Respond()
			}

			return next(ctx)
		}
	}
}
