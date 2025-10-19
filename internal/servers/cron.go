package servers

import (
	"context"
	"log/slog"

	"github.com/Shteyd/botmanager/internal/di"
)

type Cron struct {
	log       *slog.Logger
	container *di.Container
}

func NewCron(container *di.Container) *Cron {
	return &Cron{
		log:       container.Logger(),
		container: container,
	}
}

func (c *Cron) Start(ctx context.Context) {
	c.container.Cron().Start()

	err := c.container.ReminderService().Startup(ctx)
	if err != nil {
		c.log.Error("failed to start reminders", "error", err)
	}

	c.log.Debug("cron started")
}

func (c *Cron) Enabled() bool {
	return c.container.Config().Cron.Enabled
}

func (c *Cron) Stop(_ context.Context) {
	stopCtx := c.container.Cron().Stop()
	<-stopCtx.Done()
	c.log.Debug("cron stopped")
}
