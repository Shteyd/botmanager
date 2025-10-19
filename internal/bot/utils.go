package bot

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Shteyd/botmanager/internal/bot/step"
	"github.com/google/uuid"
	"gopkg.in/telebot.v4"
)

const (
	contextTimeout = 10 * time.Second
)

func botContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), contextTimeout)
}

type callbackData struct {
	unique     uniqueKey
	reminderID uuid.UUID
}

const (
	uuidStringLen = 36
)

var (
	ErrInvalidCallbackData = errors.New("invalid callback data")

	ErrInvalidCallbackReminderID = errors.New("invalid callback reminder id")
)

func parseCallbackData(str string) (callbackData, error) {
	str = strings.TrimLeft(str, "\f")
	fields := strings.Split(str, "|")
	if len(fields) == 0 {
		return callbackData{}, ErrInvalidCallbackData
	}

	uniqueKey := uniqueKey(fields[0])
	if !uniqueKey.Validate() {
		uniqueKey = uniqueKeyUnspecified
	}

	data := callbackData{unique: uniqueKey}
	for _, field := range fields {
		if len(field) != uuidStringLen {
			continue
		}

		reminderID, err := uuid.Parse(field)
		if err != nil {
			return callbackData{}, ErrInvalidCallbackReminderID
		}

		data.reminderID = reminderID
		break
	}

	return data, nil
}

func stepButtonSelector(nextStep step.Step) *telebot.ReplyMarkup {
	selector := &telebot.ReplyMarkup{}

	row := telebot.Row{
		selector.Data("Назад", uniqueKeyReminderBack.String()),
		selector.Data("Отменить", uniqueKeyReminderCancel.String()),
	}

	if nextStep == step.StepWaitDescription {
		row = append(row, selector.Data("Пропустить", uniqueKeyReminderSkip.String()))
	}

	selector.Inline(row)

	return selector
}
