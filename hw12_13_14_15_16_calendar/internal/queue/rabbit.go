package queue

import (
	"context"
	"errors"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

var ErrMalformed = errors.New("malformed notification")

type Rabbit struct {
	conn *amqp.Connection
	ch   *amqp.Channel
	name string
}

// Open подключается к RabbitMQ и подготавливает очередь уведомлений.
func Open(url, name string) (*Rabbit, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err == nil {
		_, err = ch.QueueDeclare(name, true, false, false, false, nil)
	}

	if err == nil {
		err = ch.Confirm(false)
	}

	if err != nil {
		conn.Close()
		return nil, err
	}

	return &Rabbit{conn, ch, name}, nil
}

// Close закрывает соединение с RabbitMQ.
func (q *Rabbit) Close() error { return q.conn.Close() }

// Publish отправляет сообщение в очередь RabbitMQ.
func (q *Rabbit) Publish(ctx context.Context, data []byte) error {
	deadline, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	confirm, err := q.ch.PublishWithDeferredConfirmWithContext(deadline, "", q.name, false, false,
		amqp.Publishing{ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: data})
	if err != nil {
		return err
	}

	ok, err := confirm.WaitContext(deadline)
	if err != nil {
		return err
	}

	if !ok {
		return errors.New("negative confirmation")
	}

	return nil
}

// Consume передаёт сообщения из очереди обработчику и подтверждает успешную обработку.
func (q *Rabbit) Consume(ctx context.Context, handle func([]byte) error) error {
	if err := q.ch.Qos(10, 0, false); err != nil {
		return err
	}

	messages, err := q.ch.ConsumeWithContext(ctx, q.name, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	for d := range messages {
		if err := handle(d.Body); err != nil {
			if !errors.Is(err, ErrMalformed) {
				return err
			}

			slog.Error("invalid delivery", "error", err)
			if err = d.Reject(false); err != nil {
				return err
			}

			continue
		}

		if err = d.Ack(false); err != nil {
			return err
		}
	}

	if ctx.Err() == nil {
		return errors.New("queue closed")
	}

	return nil
}
