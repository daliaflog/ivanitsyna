package worker

import (
	"context"
	"errors"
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

	for {
		if err = notify.Tick(ctx, db, b.Publish, time.Now()); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
