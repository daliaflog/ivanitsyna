package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/config"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/notify"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage/sql"
)

// Schedule через заданные промежутки времени проверяет, какие напоминания пора отправить.
func Schedule(ctx context.Context, c config.Config, b Broker) error {
	interval, err := time.ParseDuration(c.Interval)
	if err != nil || interval <= 0 {
		return errors.New("invalid scheduler interval")
	}

	db, err := sqlstorage.Open(ctx, c.DSN)
	if err != nil {
		return err
	}

	defer db.DB.Close()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	runSchedule(ctx, ticker.C, func() error {
		return notify.Tick(ctx, db, b.Publish, time.Now())
	})

	return nil
}

func runSchedule(ctx context.Context, ticks <-chan time.Time, tick func() error) {
	for ctx.Err() == nil {
		if err := tick(); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "Не удалось обработать напоминания", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticks:
		}
	}
}
