package memorystorage

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
)

type Storage struct {
	mu     sync.RWMutex
	events map[string]storage.Event
}

// New создаёт хранилище событий в памяти.
func New() *Storage {
	return &Storage{events: make(map[string]storage.Event)}
}

// Create добавляет событие в календарь.
func (s *Storage) Create(ctx context.Context, e storage.Event) error {
	return s.save(ctx, e, false)
}

// Update изменяет существующее событие.
func (s *Storage) Update(ctx context.Context, e storage.Event) error {
	return s.save(ctx, e, true)
}

func clone(e storage.Event) storage.Event {
	if e.RemindBefore != nil {
		d := *e.RemindBefore
		e.RemindBefore = &d
	}

	return e
}

func (s *Storage) save(ctx context.Context, e storage.Event, update bool) error {
	if err := e.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	current, exists := s.events[e.ID]

	if update && (!exists || current.UserID != e.UserID) {
		return storage.ErrMissing
	}

	if exists && !update {
		return storage.ErrDuplicate
	}

	for id, v := range s.events {
		if id != e.ID && v.UserID == e.UserID && v.Start.Before(e.End) && e.Start.Before(v.End) {
			return storage.ErrBusy
		}
	}

	s.events[e.ID] = clone(e)

	return nil
}

// Delete удаляет событие по его идентификатору.
func (s *Storage) Delete(ctx context.Context, id, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	if e, ok := s.events[id]; !ok || e.UserID != userID {
		return storage.ErrMissing
	}

	delete(s.events, id)

	return nil
}

// List возвращает события за указанный промежуток времени.
func (s *Storage) List(ctx context.Context, from, to time.Time) ([]storage.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := []storage.Event{}

	for _, v := range s.events {
		if !v.Start.Before(from) && v.Start.Before(to) {
			result = append(result, clone(v))
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Start.Equal(result[j].Start) {
			return result[i].ID < result[j].ID
		}

		return result[i].Start.Before(result[j].Start)
	})

	return result, nil
}
