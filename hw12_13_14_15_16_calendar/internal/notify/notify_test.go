package notify

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fake struct {
	cutoff time.Time
	sent   bool
}

// Purge удаляет события старше указанной даты.
func (f *fake) Purge(_ context.Context, t time.Time) error { f.cutoff = t; return nil }

// Dispatch выбирает одно событие, о котором пора напомнить, и передаёт уведомление на отправку.
func (f *fake) Dispatch(_ context.Context, t time.Time, send func(Message) error) (bool, error) {
	if f.sent {
		return false, nil
	}

	err := send(Message{ID: "a", UserID: "u", Start: t})
	f.sent = err == nil

	return f.sent, err
}

func TestTick(t *testing.T) {
	f := new(fake)
	now := time.Now()
	ctx := context.Background()
	fail := errors.New("fail")
	if err := Tick(ctx, f, func(context.Context, []byte) error { return fail }, now); !errors.Is(err, fail) || f.sent {
		t.Fatal(err)
	}

	err := Tick(ctx, f, func(_ context.Context, data []byte) error { return Handle(data) }, now)
	if err != nil || !f.sent || !f.cutoff.Equal(now.AddDate(-1, 0, 0)) {
		t.Fatal(err)
	}

	if Handle(nil) == nil || Handle([]byte("{}")) == nil {
		t.Fatal("invalid message accepted")
	}
}
