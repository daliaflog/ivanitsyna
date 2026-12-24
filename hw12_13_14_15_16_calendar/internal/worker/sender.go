package worker

import (
	"context"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/config"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/notify"
)

// Send получает уведомления из очереди и передаёт их на обработку.
func Send(ctx context.Context, _ config.Config, b Broker) error {
	return b.Consume(ctx, notify.Handle)
}
