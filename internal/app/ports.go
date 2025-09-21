package app

import (
	"context"

	"github.com/Shteyd/disciplinebot/internal/domain"
	"github.com/google/uuid"
)

type TelegramClient interface {
	SendMessage(ctx context.Context, userID int64, message string) error
}

type MessageTemplater interface {
	ReminderMessage(ctx context.Context, message string) (string, error)
}

type ReminderJob struct {
	Name      string
	OwnerID   int64
	OwnerName string
	Timer     string
}

type CronAction func(ctx context.Context) error

type CronJobSettings struct {
	ReminderID uuid.UUID
	Name       string
	OwnerID    int64
	Schedule   string
}

type CronClient interface {
	AddJob(ctx context.Context, settings CronJobSettings, fn CronAction) (int64, error)
	RemoveJob(ctx context.Context, jobID int64)
}

type ReminderRepository interface {
	TX(ctx context.Context) (context.Context, func(), error)
	Commit(ctx context.Context) error
	SaveReminder(ctx context.Context, reminder *domain.Reminder) error
	DeleteReminder(ctx context.Context, reminderID uuid.UUID) error
	Reminder(ctx context.Context, reminderID uuid.UUID) (*domain.Reminder, error)
	RemindersByUserID(ctx context.Context, userID int64) ([]*domain.Reminder, error)
	RemindersCount(ctx context.Context) (int64, error)
	RemindersPagination(ctx context.Context, limit, offset int32) ([]*domain.Reminder, error)
}

type RemindersJobStorage interface {
	AddReminder(reminderID uuid.UUID, jobID int64)
	DelReminder(reminderID uuid.UUID)
	GetReminder(reminderID uuid.UUID) (int64, bool)
}
