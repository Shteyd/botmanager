package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/Shteyd/botmanager/internal/domain"
)

type ReminderService struct {
	log            *slog.Logger
	txMan          TXManager
	telegramClient TelegramClient
	templates      MessageTemplater
	cronClient     ReminderCronClient
	reminderRepo   ReminderRepository
	jobStorage     RemindersJobStorage
}

func NewReminderService(
	log *slog.Logger,
	txMan TXManager,
	telegramClient TelegramClient,
	templates MessageTemplater,
	cronClient ReminderCronClient,
	reminderRepo ReminderRepository,
	jobStorage RemindersJobStorage,
) *ReminderService {
	return &ReminderService{
		log:            log,
		txMan:          txMan,
		telegramClient: telegramClient,
		templates:      templates,
		cronClient:     cronClient,
		reminderRepo:   reminderRepo,
		jobStorage:     jobStorage,
	}
}

type CreateReminderFields struct {
	UserID      int64
	Name        string
	Description string
	Timer       string
	Message     string
}

func (s *ReminderService) CreateReminder(ctx context.Context, fields CreateReminderFields) error {
	reminder := domain.NewReminder(
		fields.UserID,
		fields.Name,
		fields.Description,
		fields.Timer,
		fields.Message)

	ctx, rollback, err := s.txMan.TX(ctx)
	if err != nil {
		return fmt.Errorf("s.reminderRepo.TX: %w", err)
	}
	defer rollback()

	err = s.reminderRepo.SaveReminder(ctx, reminder)
	if err != nil {
		return fmt.Errorf("s.reminderRepo.SaveReminder: %w", err)
	}

	err = s.activateReminderJob(ctx, reminder)
	if err != nil {
		return fmt.Errorf("s.activateReminderJob: %w", err)
	}

	err = s.txMan.Commit(ctx)
	if err != nil {
		return fmt.Errorf("s.reminderRepo.Commit: %w", err)
	}

	return nil
}

func (s *ReminderService) activateReminderJob(ctx context.Context, reminder *domain.Reminder) error {
	jobID, err := s.cronClient.StartReminder(ctx, reminder, s.reminderAction(reminder.ReminderID()))
	if err != nil {
		return fmt.Errorf("s.cronClient.AddReminder: %w", err)
	}

	s.jobStorage.AddReminder(reminder.ReminderID(), jobID)

	return nil
}

func (s *ReminderService) DeleteReminder(ctx context.Context, userID int64, reminderID uuid.UUID) error {
	reminder, err := s.reminderRepo.Reminder(ctx, reminderID)
	if err != nil {
		return fmt.Errorf("s.reminderRepo.Reminder: %w", err)
	}

	jobID, found := s.jobStorage.GetReminder(reminder.ReminderID())
	if found {
		s.cronClient.RemoveReminder(ctx, jobID)
	}

	err = s.reminderRepo.DeleteReminder(ctx, reminder.ReminderID())
	if err != nil {
		return fmt.Errorf("s.reminderRepo.DeleteReminder: %w", err)
	}

	return nil
}

func (s *ReminderService) ListReminders(ctx context.Context, userID int64) ([]*domain.Reminder, error) {
	reminders, err := s.reminderRepo.RemindersByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("s.reminderRepo.RemindersByUserID: %w", err)
	}

	return reminders, nil
}

func (s *ReminderService) Reminder(ctx context.Context, userID int64, reminderID uuid.UUID) (*domain.Reminder, error) {
	reminder, err := s.reminderRepo.Reminder(ctx, reminderID)
	if err != nil {
		return nil, fmt.Errorf("s.reminderRepo.Reminder: %w", err)
	}

	return reminder, nil
}

func (s *ReminderService) reminderAction(reminderID uuid.UUID) CronAction {
	return func(ctx context.Context) error {
		reminder, err := s.reminderRepo.Reminder(ctx, reminderID)
		if err != nil {
			return fmt.Errorf("s.reminderRepo.Reminder: %w", err)
		}

		message, err := s.templates.ReminderMessage(ctx, reminder.Message())
		if err != nil {
			return fmt.Errorf("s.templates.ReminderMessage: %w", err)
		}

		err = s.telegramClient.SendMessage(ctx, reminder.UserID(), message)
		if err != nil {
			return fmt.Errorf("s.telegramClient.SendMessage: %w", err)
		}

		return nil
	}
}

const remindersBatchSize int32 = 100

func (s *ReminderService) Startup(ctx context.Context) error {
	count, err := s.reminderRepo.RemindersCount(ctx)
	if err != nil {
		return fmt.Errorf("s.reminderRepo.RemindersCount: %w", err)
	}

	if count == 0 {
		return nil
	}

	var offset int32
	for {
		reminders, err := s.reminderRepo.RemindersPagination(ctx, remindersBatchSize, offset)
		if err != nil {
			return fmt.Errorf("s.reminderRepo.RemindersPagination: %w", err)
		}

		if len(reminders) == 0 {
			break
		}

		for _, reminder := range reminders {
			err = s.activateReminderJob(ctx, reminder)
			if err != nil {
				s.log.Error("failed to activate job", "error", err,
					"reminder_id", reminder.ReminderID(),
					"user_id", reminder.UserID(),
					"name", reminder.Name(),
				)
			}
		}

		offset += remindersBatchSize
	}

	return nil
}
