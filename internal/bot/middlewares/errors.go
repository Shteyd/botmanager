package middlewares

import (
	"errors"
	"log/slog"

	"github.com/Shteyd/disciplinebot/internal/domain"
	"gopkg.in/telebot.v4"
)

const internalMessage = "Что-то пошло не так"

type ErrorTemplater interface {
	ReminderNotFound() (string, error)
}

func NewErrorHandling(log *slog.Logger, templater ErrorTemplater) telebot.MiddlewareFunc {
	return func(next telebot.HandlerFunc) telebot.HandlerFunc {
		return func(ctx telebot.Context) error {
			err := next(ctx)
			if err == nil {
				return nil
			}

			switch {
			case errors.Is(err, domain.ErrReminderNotFound):
				return ctx.Send(loadErrorTemplate(log, templater.ReminderNotFound))
			}

			log.Error("received internal error", "err", err)

			return ctx.Send(internalMessage)
		}
	}
}

func loadErrorTemplate(log *slog.Logger, action func() (string, error)) string {
	message, err := action()
	if err != nil {
		log.Error("failed to load error template", "err", err)

		return internalMessage
	}

	return message
}
