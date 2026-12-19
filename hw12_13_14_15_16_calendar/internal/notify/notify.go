package notify

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

type Message struct {
	ID, Title, UserID string
	Start             time.Time
}

type (
	Publish func(context.Context, []byte) error
	Source  interface {
		Purge(context.Context, time.Time) error
		Dispatch(context.Context, time.Time, func(Message) error) (bool, error)
	}
)

// Tick удаляет старые события и отправляет в очередь напоминания, для которых пришло время.
func Tick(ctx context.Context, s Source, publish Publish, now time.Time) error {
	if err := s.Purge(ctx, now.AddDate(-1, 0, 0)); err != nil {
		return err
	}

	for {
		sent, err := s.Dispatch(ctx, now, func(m Message) error {
			data, err := json.Marshal(m)
			if err != nil {
				return err
			}

			return publish(ctx, data)
		})
		if err != nil || !sent {
			return err
		}
	}
}

// Handle проверяет полученное уведомление и записывает его в журнал.
func Handle(data []byte) error {
	var m Message

	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}

	if m.ID == "" || m.UserID == "" || m.Start.IsZero() {
		return errors.New("invalid notification")
	}

	slog.Info("notification", "event", m.ID, "title", m.Title, "user", m.UserID, "start", m.Start)

	return nil
}
