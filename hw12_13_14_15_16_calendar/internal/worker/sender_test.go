package worker

import (
	"context"
	"testing"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/config"
)

type testBroker struct {
	Broker
	body []byte
}

func (b testBroker) Consume(_ context.Context, handle func([]byte) error) error {
	return handle(b.body)
}

func TestSend(t *testing.T) {
	ctx := context.Background()
	b := testBroker{body: []byte(`{"ID":"1","UserID":"u","Start":"2026-01-01T10:00:00Z"}`)}

	if err := Send(ctx, config.Config{}, b); err != nil {
		t.Fatal(err)
	}

	if err := Send(ctx, config.Config{}, testBroker{}); err == nil {
		t.Fatal("пустое сообщение принято")
	}
}
