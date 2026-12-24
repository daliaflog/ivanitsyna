package worker

import (
	"context"
	"errors"
	"testing"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/queue"
)

func TestDeliveryHandler(t *testing.T) {
	ctx := context.Background()
	failure := errors.New("storage unavailable")
	body := []byte(`{"ID":"event","UserID":"user","Start":"2026-01-01T10:00:00Z"}`)

	for _, tc := range []struct {
		name    string
		data    []byte
		saveErr error
		wantErr error
		calls   int
	}{
		{"success", body, nil, nil, 1},
		{"database failure", body, failure, failure, 1},
		{"broken JSON", []byte("{"), nil, queue.ErrMalformed, 0},
		{"missing fields", []byte("{}"), nil, queue.ErrMalformed, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			handle := deliveryHandler(ctx, func(_ context.Context, id string) error {
				calls++
				if id != "event" {
					t.Errorf("unexpected event ID: %q", id)
				}

				return tc.saveErr
			})

			err := handle(tc.data)

			if !errors.Is(err, tc.wantErr) || calls != tc.calls {
				t.Fatalf("error: %v, calls: %d", err, calls)
			}

			if tc.saveErr != nil && errors.Is(err, queue.ErrMalformed) {
				t.Fatal("ошибка хранилища помечена как ошибка сообщения")
			}
		})
	}
}
