package logger

import (
	"io"
	"log/slog"
	"os"
)

// Setup настраивает журнал приложения и уровень детализации сообщений.
func Setup(level string) error {
	return setup(level, os.Stdout)
}

// WithFile дублирует журнал в файл. После остановки сервера нужно вызвать возвращённую функцию.
func WithFile(level, path string) (func(), error) {
	if path == "" {
		return func() {}, Setup(level)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}

	if err = setup(level, io.MultiWriter(os.Stdout, f)); err != nil {
		_ = f.Close()
		return nil, err
	}

	return func() { _ = f.Close() }, nil
}

func setup(level string, out io.Writer) error {
	var l slog.Level

	if err := l.UnmarshalText([]byte(level)); err != nil {
		return err
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: l})))

	return nil
}
