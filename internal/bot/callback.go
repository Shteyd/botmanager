package bot

import (
	"fmt"

	"gopkg.in/telebot.v4"

	"github.com/Shteyd/botmanager/internal/bot/step"
	"github.com/Shteyd/botmanager/internal/lib/async"
)

const (
	deleteButtonText = "Удалить"
)

func (h *CommandsHandler) Callback(c telebot.Context) error {
	ctx, cancel := botContext()
	defer cancel()

	callback := c.Callback()

	data, err := parseCallbackData(callback.Data)
	if err != nil {
		return fmt.Errorf("parseCallbackData: %w", err)
	}

	if data.unique.Is(uniqueKeyReminderDelete) {
		err := h.reminderService.DeleteReminder(ctx, c.Chat().ID, data.reminderID)
		if err != nil {
			return fmt.Errorf("reminderService.DeleteReminder: %w", err)
		}

		if err := c.Delete(); err != nil {
			return fmt.Errorf("c.Delete: %w", err)
		}

		return c.Send("Напоминание удалено")
	}

	if data.unique.Is(uniqueKeyReminderBack) {
		step, ok := h.stepCache.GetStep(c.Chat().ID)
		if !ok {
			return nil
		}

		prevStep, ok := h.stepCache.PreviousStep(c.Chat().ID)
		if !ok {
			return nil
		}

		if step == prevStep {
			return nil
		}

		return c.Send(prevStep.Action(), stepButtonSelector(prevStep.Step))
	}

	if data.unique.Is(uniqueKeyReminderCancel) {
		h.stepCache.DeleteStep(c.Chat().ID)

		return c.Delete()
	}

	if data.unique.Is(uniqueKeyReminderSkip) {
		currentStep, ok := h.stepCache.GetStep(c.Chat().ID)
		if !ok {
			return nil
		}

		if currentStep.Step != step.StepWaitDescription {
			return nil
		}

		if err := h.compliteCreateReminder(ctx, c, currentStep); err != nil {
			return fmt.Errorf("c.compliteCreateReminder: %w", err)
		}

		return c.Delete()
	}

	return async.NewErrorWaiter(func() error {
		reminder, err := h.reminderService.Reminder(ctx, c.Chat().ID, data.reminderID)
		if err != nil {
			return fmt.Errorf("reminderService.Reminder: %w", err)
		}

		message, err := h.templateRender.ShowReminder(ctx, reminder)
		if err != nil {
			return fmt.Errorf("templateRender.ShowReminder: %w", err)
		}

		selector := &telebot.ReplyMarkup{}

		selector.Inline(selector.Row(
			selector.Data(deleteButtonText, uniqueKeyReminderDelete.String(), reminder.ReminderID().String()),
		))

		return c.Send(message, selector)
	}).Wait(ctx)
}
