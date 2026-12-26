package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	MetricsAddr  string
	DatabaseURL  string
	RabbitURL    string
	SMTPHost     string
	SMTPPort     int
	SMTPFrom     string
	SMTPUser     string
	SMTPPassword string
}

func Load() (Config, error) {
	cfg := Config{
		MetricsAddr:  env("METRICS_ADDR", ":8082"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		RabbitURL:    os.Getenv("RABBITMQ_URL"),
		SMTPHost:     env("SMTP_HOST", "localhost"),
		SMTPPort:     envInt("SMTP_PORT", 1025),
		SMTPFrom:     env("SMTP_FROM", "FIAP X <no-reply@fiapx.local>"),
		SMTPUser:     os.Getenv("SMTP_USERNAME"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
	}
	for name, value := range map[string]string{"DATABASE_URL": cfg.DatabaseURL, "RABBITMQ_URL": cfg.RabbitURL} {
		if value == "" {
			return Config{}, fmt.Errorf("%s is required", name)
		}
	}
	return cfg, nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envInt(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return fallback
	}
	return value
}
