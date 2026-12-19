package app

import (
	"context"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
)

type App struct{ storage.Store }

// Period возвращает события за день, неделю или месяц, начиная с полуночи указанной даты.
func (a App) Period(ctx context.Context, date time.Time, period string) ([]storage.Event, error) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	var end time.Time

	switch period {
	case "day":
		end = start.AddDate(0, 0, 1)
	case "week":
		end = start.AddDate(0, 0, 7)
	case "month":
		end = start.AddDate(0, 1, 0)
	default:
		return nil, storage.ErrInvalid
	}

	return a.List(ctx, start, end)
}
