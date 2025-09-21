package di

import (
	"github.com/Shteyd/disciplinebot/internal/app"
)

func (c *Container) ReminderService() *app.ReminderService {
	if c.reminderService != nil {
		return c.reminderService
	}

	c.reminderService = app.NewReminderService(
		c.Logger(),
		c.TGClient(),
		c.Templater(),
		c.CronClient(),
		c.ReminderRepository(),
		c.ReminderCache(),
	)
	return c.reminderService
}
