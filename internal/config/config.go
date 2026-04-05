package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	defaultAddr            = "127.0.0.1:8080"
	defaultHistoryLimit    = 50
	defaultShutdownTimeout = 5 * time.Second
)

type Config struct {
	Addr            string
	HistoryLimit    int
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Addr:            envOrDefault("IM_ADDR", defaultAddr),
		HistoryLimit:    defaultHistoryLimit,
		ShutdownTimeout: defaultShutdownTimeout,
	}

	if raw := os.Getenv("IM_HISTORY_LIMIT"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value <= 0 {
			return Config{}, fmt.Errorf("invalid IM_HISTORY_LIMIT: %q", raw)
		}
		cfg.HistoryLimit = value
	}

	if raw := os.Getenv("IM_SHUTDOWN_TIMEOUT"); raw != "" {
		value, err := time.ParseDuration(raw)
		if err != nil || value <= 0 {
			return Config{}, fmt.Errorf("invalid IM_SHUTDOWN_TIMEOUT: %q", raw)
		}
		cfg.ShutdownTimeout = value
	}

	return cfg, nil
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
