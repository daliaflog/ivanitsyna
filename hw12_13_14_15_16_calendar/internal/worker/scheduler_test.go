package worker

import (
	"context"
	"testing"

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
