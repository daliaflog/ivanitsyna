package worker

import (
	"context"
	"testing"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/config"
)

func TestScheduleInvalidInterval(t *testing.T) {
	for _, interval := range []string{"", "bad", "0s", "-1s"} {
		err := Schedule(context.Background(), config.Config{Interval: interval}, nil)

		if err == nil || err.Error() != "invalid scheduler interval" {
			t.Errorf("Schedule(%q): %v", interval, err)
		}
	}
}

func TestScheduleRetriesAfterError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ticks := make(chan time.Time, 1)
	ticks <- time.Now()
	calls := 0

	runSchedule(ctx, ticks, func() error {
		calls++
		if calls == 1 {
			return context.DeadlineExceeded
		}

		cancel()
		return nil
	})

	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}

	runSchedule(ctx, ticks, func() error {
		t.Fatal("запуск после отмены")
		return nil
	})
}
