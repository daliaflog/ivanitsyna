package config

import (
	"encoding/json"
	"os"
)

type Config struct{ HTTP, GRPC, LogLevel, LogFile, DSN, AMQP, Queue, Interval string }

// Load читает настройки календаря из файла.
func Load(path string) (Config, error) {
	var c Config

	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}

	if err = json.Unmarshal(data, &c); err != nil {
		return c, err
	}

	if dsn := os.Getenv("CALENDAR_DSN"); dsn != "" {
		c.DSN = dsn
	}

	if url := os.Getenv("CALENDAR_AMQP"); url != "" {
		c.AMQP = url
	}

	return c, nil
}
