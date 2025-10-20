package bot

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gopkg.in/telebot.v4"

	"github.com/Shteyd/botmanager/internal/app"
	"github.com/Shteyd/botmanager/internal/bot/step"
	"github.com/Shteyd/botmanager/internal/domain"
	"github.com/Shteyd/botmanager/internal/lib/async"
)

type ReminderService interface {
	CreateReminder(ctx context.Context, fields app.CreateReminderFields) error
	DeleteReminder(ctx context.Context, userID int64, reminderID uuid.UUID) error
	ListReminders(ctx context.Context, userID int64) ([]*domain.Reminder, error)
	Reminder(ctx context.Context, userID int64, reminderID uuid.UUID) (*domain.Reminder, error)
}

type TemplateRender interface {
	ShowReminder(ctx context.Context, reminder *domain.Reminder) (string, error)
	ReminderHelp() (string, error)
}

type CommandsHandler struct {
	menuSelector    *telebot.ReplyMarkup
	stepCache       *step.StepCache
	reminderService ReminderService
	templateRender  TemplateRender
}

func NewCommandsHandler(reminderService ReminderService, templateRender TemplateRender) *CommandsHandler {
	return &CommandsHandler{
		stepCache:       step.NewStepCache(),
		reminderService: reminderService,
		templateRender:  templateRender,
	}
}

func (h *CommandsHandler) RegisterCommands(bot *telebot.Bot) {
	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}
	h.menuSelector = menu

	createBtn := menu.Text("Создать напоминание")
	listBtn := menu.Text("Посмотреть список")
	helpBtn := menu.Text("Помощь")

	menu.Reply(
		menu.Row(createBtn),
		menu.Row(listBtn),
		menu.Row(helpBtn),
	)

	bot.Handle("/start", h.Start)
	bot.Handle(&createBtn, h.CreateReminder)
	bot.Handle(&listBtn, h.ShowReminders)
	bot.Handle(&helpBtn, h.Help)
	bot.Handle(telebot.OnCallback, h.Callback)
	bot.Handle(telebot.OnText, h.Text)
}

func (h *CommandsHandler) Start(c telebot.Context) error {
	return c.Send("Привет, я напоминалка", h.menuSelector)
}

func (h *CommandsHandler) CreateReminder(c telebot.Context) error {
	step := h.stepCache.InitStep(c.Chat().ID)

	return c.Send(step.Action(), stepButtonSelector(step.Step))
}

func (h *CommandsHandler) Help(c telebot.Context) error {
	message, err := h.templateRender.ReminderHelp()
	if err != nil {
		return fmt.Errorf("h.templateRender.ReminderHelp: %w", err)
	}

	return c.Send(message, telebot.ModeMarkdown)
}

func (h *CommandsHandler) ShowReminders(c telebot.Context) error {
	ctx, cancel := botContext()
	defer cancel()

	waiter := async.NewErrorWaiter(func() error {
		reminders, err := h.reminderService.ListReminders(ctx, c.Chat().ID)
		if err != nil {
			return fmt.Errorf("reminderService.ListReminders: %w", err)
		}

		if len(reminders) == 0 {
			return c.Send("Напоминаний нет")
		}

		selector := &telebot.ReplyMarkup{}

		buttons := make([]telebot.Row, 0, len(reminders))
		for _, reminder := range reminders {
			buttons = append(buttons, selector.Row(
				selector.Data(reminder.Name(),
					uniqueKeyReminder.String(),
					reminder.ReminderID().String(),
				),
			))
		}

		selector.Inline(buttons...)

		return c.Send("Список напоминаний:", selector)
	})

	return waiter.Wait(ctx)
}
