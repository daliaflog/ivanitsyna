package worker

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/config"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/logger"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/queue"
)

type Broker interface {
	Publish(context.Context, []byte) error
	Consume(context.Context, func([]byte) error) error
}

type Job func(context.Context, config.Config, Broker) error

// Main запускает службу уведомлений с переданными настройками.
func Main(job Job) {
	path := flag.String("config", "configs/config.json", "configuration file")
	flag.Parse()
	if err := run(*path, job); err != nil {
		slog.Error("worker", "error", err)
		os.Exit(1)
	}
}

func run(path string, job Job) error {
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}

	if err = logger.Setup(cfg.LogLevel); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	broker, err := queue.Open(cfg.AMQP, cfg.Queue)
	if err != nil {
		return err
	}

	defer broker.Close()

	if addr := os.Getenv("CALENDAR_HEALTH"); addr != "" {
		srv, err := health(addr)
		if err != nil {
			return err
		}

		defer srv.Close()
	}

	return job(ctx, cfg, broker)
}
