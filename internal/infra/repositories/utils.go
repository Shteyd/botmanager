package repositories

import (
	"github.com/Shteyd/disciplinebot/internal/domain"
	"github.com/Shteyd/disciplinebot/internal/infra/repositories/querier"
)

func remindersToDomain(vv []querier.Reminder) []*domain.Reminder {
	reminders := make([]*domain.Reminder, 0, len(vv))
	for _, v := range vv {
		reminders = append(reminders, reminderToDomain(v))
	}

	return reminders
}

func reminderToDomain(v querier.Reminder) *domain.Reminder {
	return domain.RehydrateReminder(
		v.ReminderID,
		v.UserID,
		v.Name,
		unptr(v.Description),
		v.TimeInterval,
		v.Message,
		v.CreatedAt,
		v.UpdatedAt,
	)
}

func ptr[T any](v T) *T {
	return &v
}

func unptr[T any](v *T) T {
	if v != nil {
		return *v
	}

	var zero T
	return zero
}
