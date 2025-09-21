package crons

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/Shteyd/disciplinebot/internal/app"
)

var _ app.CronClient = (*Cron)(nil)

type Cron struct {
	log    *slog.Logger
	driver *cron.Cron
}

func NewCron(
	log *slog.Logger,
	driver *cron.Cron,
) *Cron {
	return &Cron{
		log:    log,
		driver: driver,
	}
}

func (c *Cron) AddJob(ctx context.Context, settings app.CronJobSettings, action app.CronAction) (int64, error) {
	entryID, err := c.driver.AddFunc(settings.Name, wrapHandler(c.log, settings, action))
	if err != nil {
		return 0, fmt.Errorf("cron.AddFunc: %w", err)
	}

	return int64(entryID), nil
}

func (c *Cron) RemoveJob(_ context.Context, jobID int64) {
	c.driver.Remove(cron.EntryID(jobID))
}

const defaultJobTimeout = 10 * time.Second

func wrapHandler(log *slog.Logger, settings app.CronJobSettings, action func(ctx context.Context) error) func() {
	logger := log.With(
		slog.String("job_name", settings.Name),
		slog.Int64("job_owner_id", settings.OwnerID),
	)

	return func() {
		defer func() {
			if p := recover(); p != nil {
				logger.Error("received panic in job", "err", p)
			}
		}()

		ctx, cancel := context.WithTimeout(context.Background(), defaultJobTimeout)
		defer cancel()

		err := action(ctx)
		if err != nil {
			logger.Error("job failed", "err", err)
		}
	}
}
