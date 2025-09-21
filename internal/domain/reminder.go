package domain

import (
	"time"

	"github.com/google/uuid"
)

type Reminder struct {
	reminderID   uuid.UUID
	userID       int64
	name         string
	description  string
	timeInterval string
	message      string
	createdAt    time.Time
	updatedAt    time.Time
}

func NewReminder(
	userID int64,
	name string,
	description string,
	timeInterval string,
	message string,
) *Reminder {
	return &Reminder{
		reminderID:   uuid.New(),
		userID:       userID,
		name:         name,
		description:  description,
		timeInterval: timeInterval,
		message:      message,
		createdAt:    time.Now().UTC(),
		updatedAt:    time.Now().UTC(),
	}
}

func (r *Reminder) ReminderID() uuid.UUID { return r.reminderID }

func (r *Reminder) UserID() int64 { return r.userID }

func (r *Reminder) Name() string { return r.name }

func (r *Reminder) Description() string { return r.description }

func (r *Reminder) TimeInterval() string { return r.timeInterval }

func (r *Reminder) Message() string { return r.message }

func (r *Reminder) CreatedAt() time.Time { return r.createdAt }

func (r *Reminder) UpdatedAt() time.Time { return r.updatedAt }

func RehydrateReminder(
	reminderID uuid.UUID,
	userID int64,
	name string,
	description string,
	timeInterval string,
	message string,
	createdAt time.Time,
	updatedAt time.Time,
) *Reminder {
	return &Reminder{
		reminderID:   reminderID,
		userID:       userID,
		name:         name,
		description:  description,
		timeInterval: timeInterval,
		message:      message,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
	}
}
