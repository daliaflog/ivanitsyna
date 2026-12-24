package sqlstorage

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/notify"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
)

// TestPostgresNotifications проверяет хранилище на отдельной временной базе данных.
func TestPostgresNotifications(t *testing.T) {
	dsn := os.Getenv("OTUS_TEST_DSN")

	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}

	ctx := context.Background()
	s, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}

	defer s.DB.Close()

	for _, file := range []string{"001_events.sql", "002_notifications.sql"} {
		data, err := os.ReadFile("../../../migrations/" + file)
		if err != nil {
			t.Fatal(err)
		}

		if _, err = s.DB.ExecContext(ctx, string(data)); err != nil {
			t.Fatal(err)
		}
	}

	now := time.Now().UTC().Truncate(time.Second)
	d := time.Hour
	e := storage.Event{
		ID: "test", UserID: "test", Title: "x",
		Start: now.Add(time.Minute), End: now.Add(time.Hour), RemindBefore: &d,
	}
	if err = s.Create(ctx, e); err != nil {
		t.Fatal(err)
	}

	defer s.Delete(ctx, e.ID, e.UserID)

	e.ID = "conflict"
	if err = s.Create(ctx, e); !errors.Is(err, storage.ErrBusy) {
		t.Fatal(err)
	}

	items, err := s.List(ctx, now, e.End)
	if err != nil || len(items) != 1 || *items[0].RemindBefore != d {
		t.Fatal(items, err)
	}

	calls := 0
	publish := func(_ context.Context, data []byte) error { calls++; return notify.Handle(data) }

	for range 2 {
		if err = notify.Tick(ctx, s, publish, now); err != nil {
			t.Fatal(err)
		}
	}

	if calls != 1 {
		t.Fatal(calls)
	}

	e.ID = "test"
	e.Start = now.AddDate(-2, 0, 0)
	e.End = e.Start.Add(time.Hour)
	if err = s.Update(ctx, e); err != nil {
		t.Fatal(err)
	}

	if err = s.Purge(ctx, now.AddDate(-1, 0, 0)); err != nil {
		t.Fatal(err)
	}

	if !errors.Is(s.Delete(ctx, e.ID, e.UserID), storage.ErrMissing) {
		t.Fatal("expired event retained")
	}
}
