package logger

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileLog(t *testing.T) {
	defer slog.SetDefault(slog.Default())

	dir := t.TempDir()
	if _, err := WithFile("info", dir); err == nil {
		t.Fatal("ожидалась ошибка открытия каталога")
	}

	path := filepath.Join(dir, "calendar.log")
	for range 2 {
		closeLog, err := WithFile("warn", path)
		if err != nil {
			t.Fatal(err)
		}

		slog.Info("skip")
		slog.Warn("keep")
		closeLog()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Count(string(data), "keep") != 2 || strings.Contains(string(data), "skip") {
		t.Fatal(string(data))
	}
}
