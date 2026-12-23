package storage

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrBusy      = errors.New("date busy")
	ErrMissing   = errors.New("event not found")
	ErrInvalid   = errors.New("invalid event")
	ErrDuplicate = errors.New("duplicate id")
)

type Event struct {
	ID    string
	Title string

	UserID, Description string
	Start, End          time.Time
	RemindBefore        *time.Duration
}

// Validate проверяет обязательные поля события, время начала и окончания и срок напоминания.
func (e Event) Validate() error {
	if e.ID == "" || strings.TrimSpace(e.Title) == "" || e.UserID == "" || e.Start.IsZero() || !e.End.After(e.Start) {
		return ErrInvalid
	}

	if e.RemindBefore != nil && *e.RemindBefore < 0 {
		return ErrInvalid
	}

	return nil
}

type Store interface {
	Create(context.Context, Event) error
	Update(context.Context, Event) error
	Delete(context.Context, string, string) error
	List(context.Context, time.Time, time.Time) ([]Event, error)
}
