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

// Decode разбирает уведомление и проверяет обязательные поля.
func Decode(data []byte) (Message, error) {
	var m Message

	if err := json.Unmarshal(data, &m); err != nil {
		return m, err
	}

	if m.ID == "" || m.UserID == "" || m.Start.IsZero() {
		return m, errors.New("invalid notification")
	}

	return m, nil
}

// Log записывает сведения об уведомлении в журнал.
func Log(m Message) {
	slog.Info("notification", "event", m.ID, "title", m.Title, "user", m.UserID, "start", m.Start)
}

// Process проверяет уведомление, записывает его в журнал и возвращает идентификатор события.
func Process(data []byte) (string, error) {
	m, err := Decode(data)
	if err != nil {
		return "", err
	}

	Log(m)

	return m.ID, nil
}

// Handle обрабатывает уведомление, когда идентификатор события не нужен.
func Handle(data []byte) error {
	_, err := Process(data)

	return err
}
