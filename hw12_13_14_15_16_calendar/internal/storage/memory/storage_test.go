package memorystorage

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
)

func TestStorage(t *testing.T) {
	ctx := context.Background()
	s := New()
	now := time.Now()
	e := storage.Event{ID: "a", Title: "x", UserID: "u", Start: now, End: now.Add(time.Hour)}
	if !errors.Is(s.Update(ctx, e), storage.ErrMissing) {
		t.Fatal("missing")
	}

	if err := s.Create(ctx, e); err != nil {
		t.Fatal(err)
	}

	if !errors.Is(s.Create(ctx, e), storage.ErrDuplicate) {
		t.Fatal("duplicate")
	}

	e.ID = "b"
	if !errors.Is(s.Create(ctx, e), storage.ErrBusy) {
		t.Fatal("busy")
	}

	e.Start = e.End
	e.End = e.Start.Add(time.Hour)
	if err := s.Create(ctx, e); err != nil {
		t.Fatal(err)
	}

	e.Title = "updated"
	if err := s.Update(ctx, e); err != nil {
		t.Fatal(err)
	}

	list, err := s.List(ctx, e.Start, e.End)
	if err != nil || len(list) != 1 || list[0].Title != e.Title {
		t.Fatal(list, err)
	}

	if s.Delete(ctx, e.ID, e.UserID) != nil || !errors.Is(s.Delete(ctx, e.ID, e.UserID), storage.ErrMissing) {
		t.Fatal("delete")
	}
}

func TestConcurrentCreation(t *testing.T) {
	s := New()
	ctx := context.Background()
	now := time.Now()
	var wg sync.WaitGroup

	for range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()

			e := storage.Event{ID: "a", Title: "x", UserID: "u", Start: now, End: now.Add(time.Hour)}
			err := s.Create(ctx, e)
			if err != nil && !errors.Is(err, storage.ErrDuplicate) {
				t.Error(err)
			}
		}()
	}

	wg.Wait()
	list, err := s.List(ctx, now, now.Add(time.Hour))
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
}
