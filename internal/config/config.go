package config

import (
	"log/slog"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr                string        `env:"HTTP_ADDR" envDefault:":8080"`
	DB                      DBConfig      `envPrefix:"DB_"`
	RedisAddr               string        `env:"REDIS_ADDR" envDefault:"localhost:6379"`
	WebhookURL              string        `env:"WEBHOOK_URL" envDefault:"http://localhost:9090/webhook"`
	OperatorAPIKey          string        `env:"OPERATOR_API_KEY" envDefault:"sekret"`
	StatsTimeWindowMinutes  int           `env:"STATS_TIME_WINDOW_MINUTES" envDefault:"15"`
	WebhookRetryMaxAttempts int           `env:"WEBHOOK_RETRY_MAX_ATTEMPTS" envDefault:"3"`
	WebhookRetryBaseDelay   time.Duration `env:"WEBHOOK_RETRY_BASE_DELAY" envDefault:"1s"`
	AppReadTimeout          time.Duration `env:"APP_READ_TIMEOUT" envDefault:"30s"`
	AppWriteTimeout         time.Duration `env:"APP_WRITE_TIMEOUT" envDefault:"30s"`
}

type DBConfig struct {
	Host     string `env:"HOST" envDefault:"localhost"`
	Port     int    `env:"PORT" envDefault:"5432"`
	User     string `env:"USER" envDefault:"postgres"`
	Password string `env:"PASSWORD" envDefault:"password"`
	Name     string `env:"NAME" envDefault:"geoalert"`
	SSLMode  string `env:"SSL_MODE" envDefault:"disable"`
}

// Load загружает конфигурацию из окружения и .env файла (если существует)
func Load() (*Config, error) {
	if _, err := os.Stat(".env"); err == nil {
		if err = godotenv.Load(); err != nil {
			slog.Warn("failed to load .env file", "error", err)
		}
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
