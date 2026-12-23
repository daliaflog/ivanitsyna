package sqlstorage

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
)

func TestPostgres(t *testing.T) {
	dsn := os.Getenv("CALENDAR_TEST_DSN")
	if dsn == "" {
		t.Skip("Для проверки PostgreSQL задайте CALENDAR_TEST_DSN")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()

	migration, err := os.ReadFile("../../../migrations/001_events.sql")
	if err != nil {
		t.Fatal(err)
	}

	// Отдельная схема защищает данные и проверяет миграцию с нуля.
	db.DB.SetMaxOpenConns(1)
	schema := "calendar_test_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.DB.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.DB.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")

	if _, err = db.DB.ExecContext(ctx, "SET search_path TO "+schema+",public"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.DB.ExecContext(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	event := storage.Event{ID: "first", UserID: "alice", Title: "Встреча", Start: start, End: start.Add(time.Hour)}
	if err = db.Create(ctx, event); err != nil {
		t.Fatal(err)
	}

	duplicate := event
	duplicate.UserID = "bob"
	if err = db.Create(ctx, duplicate); !errors.Is(err, storage.ErrDuplicate) {
		t.Fatalf("duplicate: %v", err)
	}

	overlap := event
	overlap.ID = "second"
	if err = db.Create(ctx, overlap); !errors.Is(err, storage.ErrBusy) {
		t.Fatalf("overlap: %v", err)
	}

	if err = db.Update(ctx, duplicate); !errors.Is(err, storage.ErrMissing) {
		t.Fatalf("foreign update: %v", err)
	}

	if err = db.Delete(ctx, event.ID, duplicate.UserID); !errors.Is(err, storage.ErrMissing) {
		t.Fatalf("foreign delete: %v", err)
	}

	event.Title = "Планирование"
	if err = db.Update(ctx, event); err != nil {
		t.Fatal(err)
	}

	events, err := db.List(ctx, start, event.End)
	if err != nil || len(events) != 1 || events[0].ID != event.ID || events[0].Title != event.Title {
		t.Fatalf("after update: %v, %v", events, err)
	}

	if err = db.Delete(ctx, event.ID, event.UserID); err != nil {
		t.Fatal(err)
	}

	events, err = db.List(ctx, start, event.End)
	if err != nil || len(events) != 0 {
		t.Fatalf("after delete: %v, %v", events, err)
	}
}
