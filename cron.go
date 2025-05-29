package main

import (
	"log/slog"
	"time"

	"github.com/go-co-op/gocron/v2"
)

type NotifySender interface {
	SendMessage(msg string) error
}

type Cron struct {
	engine gocron.Scheduler
	sender NotifySender
}

func newCron(sender NotifySender, loc *time.Location) *Cron {
	engine, err := gocron.NewScheduler(
		gocron.WithLocation(loc),
	)
	if err != nil {
		exit("failed to create cron engine", "err", err)
	}

	cron := &Cron{
		engine: engine,
		sender: sender,
	}

	_, err = engine.NewJob(gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(8, 0, 0))),
		cron.notifyCreateNoteJob())
	if err != nil {
		exit("failed to create cron job", "err", err)
	}

	_, err = engine.NewJob(gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(20, 0, 0))),
		cron.notifyFillNoteJob())
	if err != nil {
		exit("failed to create cron job", "err", err)
	}

	return cron
}

func (c *Cron) Start() {
	c.engine.Start()
}

func (c *Cron) Stop() {
	err := c.engine.Shutdown()
	if err != nil {
		slog.Error("failed to shutdown cron engine", "err", err)
	}
}

func (c *Cron) notifyCreateNoteJob() gocron.Task {
	const jobName = "notifyCreateNote"

	return gocron.NewTask(func() {
		err := c.sender.SendMessage("Не забываем создать заметку!")
		if err != nil {
			slog.Error("failed to send message", "job", jobName, "err", err)
		}
	})
}

func (c *Cron) notifyFillNoteJob() gocron.Task {
	const jobName = "notifyFillNote"

	return gocron.NewTask(func() {
		err := c.sender.SendMessage("Не забываем заполнить заметки!")
		if err != nil {
			slog.Error("failed to send message", "job", jobName, "err", err)
		}
	})
}
