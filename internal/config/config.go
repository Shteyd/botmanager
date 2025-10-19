package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	"github.com/Shteyd/botmanager/internal/lib/database"
)

const projectPrefix = "TGBOT"

type Config struct {
	// Service timezone.
	Timezone string `envconfig:"TIMEZONE" default:"Europe/Moscow"`

	// Telegram whitelist users.
	Whitelist []int64 `envconfig:"WHITELIST" required:"true"`

	// Cron job config.
	Cron Cron `envconfig:"CRON" required:"true"`

	// Telegram bot config.
	Telegram Telegram `envconfig:"TELEGRAM" required:"true"`

	// Database config.
	DB database.Config `envconfig:"DB" required:"true"`
}

type Cron struct {
	// Cron job enabled.
	Enabled bool `envconfig:"ENABLED" default:"true"`
}

type Telegram struct {
	// Telegram bot enabled.
	Enabled bool `envconfig:"ENABLED" default:"true"`
	// Telegram bot API token.
	Token string `envconfig:"TOKEN" required:"true"`
	// Timeout for long poller.
	Timeout time.Duration `envconfig:"TIMEOUT" default:"10s"`
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("config: failed load env: %w", err)
	}

	cfg := new(Config)
	err := envconfig.Process(projectPrefix, cfg)
	if err != nil {
		return nil, fmt.Errorf("config: failed to parse env: %w", err)
	}

	return cfg, nil
}
