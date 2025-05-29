package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

var (
	ErrConfigMissing = fmt.Errorf("config is missing")
)

type Config struct {
	TGBotToken   string
	TGBotOwnerId int64
}

func loadConfig() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	token := os.Getenv("TGBOT_TOKEN")
	if token == "" {
		return cfg, fmt.Errorf("%w: TGBOT_TOKEN is not set", ErrConfigMissing)
	}

	ownerId, err := strconv.Atoi(os.Getenv("TGBOT_OWNERID"))
	if err != nil {
		return cfg, fmt.Errorf("%w: TGBOT_OWNERID is not set", ErrConfigMissing)
	}

	return Config{
		TGBotToken:   token,
		TGBotOwnerId: int64(ownerId),
	}, nil
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)
	defer cancel()

	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		exit("failed to load location", "err", err)
	}

	cfg, err := loadConfig()
	if err != nil {
		exit("failed to load config", "err", err)
	}

	tgbot := newTgbot(cfg)

	cron := newCron(tgbot, loc)

	go tgbot.Start()
	go cron.Start()

	tgbot.SendMessage("Bot is started")

	<-ctx.Done()

	tgbot.SendMessage("Bot is stopped")

	cron.Stop()
	tgbot.Stop()
}

func exit(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}
