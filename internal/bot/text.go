package bot

import (
	"context"
	"fmt"
	"unicode/utf8"

	"github.com/robfig/cron/v3"
	"gopkg.in/telebot.v4"

	"github.com/Shteyd/botmanager/internal/app"
	"github.com/Shteyd/botmanager/internal/bot/step"
	"github.com/Shteyd/botmanager/internal/lib/async"
)

func (h *CommandsHandler) Text(c telebot.Context) error {
	ctx, cancel := botContext()
	defer cancel()

	userID := c.Chat().ID

	userStep, found := h.stepCache.GetStep(userID)
	if !found {
		return nil
	}

	messageText := c.Message().Text

	switch userStep.Step {
	case step.StepWaitName:
		if utf8.RuneCountInString(messageText) > 64 {
			return c.Send("Слишком длинное имя")
		}

		userStep.Name = messageText
	case step.StepWaitMessage:
		if utf8.RuneCountInString(messageText) > 255 {
			return c.Send("Слишком длинное сообщение")
		}

		userStep.Message = messageText
	case step.StepWaitTimer:
		if _, err := cron.ParseStandard(messageText); err != nil {
			return c.Send("Некорректное время")
		}

		userStep.Timer = messageText
	case step.StepWaitDescription:
		if utf8.RuneCountInString(messageText) > 255 {
			return c.Send("Слишком длинное описание")
		}

		userStep.Description = messageText
	}

	nextStep := userStep.NextStep()
	userStep.Step = nextStep

	if nextStep != step.StepWaitComplete {
		h.stepCache.PutStep(userStep)

		return c.Send(nextStep.Action(), stepButtonSelector(nextStep))
	}

	return h.compliteCreateReminder(ctx, c, userStep)
}

func (h *CommandsHandler) compliteCreateReminder(ctx context.Context, c telebot.Context, currentStep step.UserStep) error {
	return async.NewErrorWaiter(func() error {
		err := h.reminderService.CreateReminder(ctx, app.CreateReminderFields{
			UserID:      currentStep.UserID,
			Name:        currentStep.Name,
			Description: currentStep.Description,
			Timer:       currentStep.Timer,
			Message:     currentStep.Message,
		})
		if err != nil {
			return fmt.Errorf("h.reminderService.CreateReminder: %w", err)
		}

		h.stepCache.DeleteStep(currentStep.UserID)

		return c.Send("Напоминание создано", h.menuSelector)
	}).Wait(ctx)
}
