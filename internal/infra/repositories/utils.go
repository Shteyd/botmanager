package repositories

import (
	"github.com/Shteyd/botmanager/internal/domain"
	"github.com/Shteyd/botmanager/internal/infra/repositories/querier"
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
		v.Description,
		v.TimeInterval,
		v.Message,
		v.CreatedAt,
		v.UpdatedAt,
	)
}
