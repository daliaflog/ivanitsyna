package worker

import (
	"context"
	"errors"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/config"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/notify"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/queue"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage/sql"
)

// Send получает уведомления из очереди и передаёт их на обработку.
func Send(ctx context.Context, c config.Config, b Broker) error {
	db, err := sqlstorage.Open(ctx, c.DSN)
	if err != nil {
		return err
	}

	defer db.DB.Close()

	return b.Consume(ctx, deliveryHandler(ctx, db.Delivered))
}

// deliveryHandler помечает некорректные сообщения для отклонения.
// Ошибку записи в базу возвращает без этой пометки, чтобы сохранить возможность повтора.
func deliveryHandler(ctx context.Context, delivered func(context.Context, string) error) func([]byte) error {
	return func(body []byte) error {
		id, err := notify.Process(body)
		if err != nil {
			return errors.Join(queue.ErrMalformed, err)
		}

		return delivered(ctx, id)
	}
}
