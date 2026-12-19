package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/app"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/config"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/logger"
	rpc "github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/server/grpc"
	internalhttp "github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/server/http"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage/memory"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage/sql"
)

var configFile string

func init() {
	flag.StringVar(&configFile, "config", "configs/config.json", "Path to configuration file")
}

func main() {
	version := flag.Bool("version", false, "print version")
	flag.Parse()

	if flag.Arg(0) == "version" || *version {
		printVersion()
		return
	}

	if err := run(configFile); err != nil {
		slog.Error("calendar", "error", err)
		os.Exit(1)
	}
}

func run(path string) error {
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}

	closeLog, err := logger.WithFile(cfg.LogLevel, cfg.LogFile)
	if err != nil {
		return err
	}
	defer closeLog()

	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()

	var store storage.Store = memorystorage.New()

	if cfg.DSN != "" {
		db, err := sqlstorage.Open(ctx, cfg.DSN)
		if err != nil {
			return err
		}

		defer db.DB.Close()

		store = db
	}

	service := app.App{Store: store}
	srv := internalhttp.New(cfg.HTTP, service)
	failed := make(chan error, 2)
	listener, err := net.Listen("tcp", cfg.GRPC)
	if err != nil {
		return err
	}

	server := rpc.New(service)
	defer server.Stop()

	go func() { failed <- server.Serve(listener) }()

	go func() { failed <- srv.ListenAndServe() }()

	select {
	case err := <-failed:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}

	timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return srv.Shutdown(timeout)
}
