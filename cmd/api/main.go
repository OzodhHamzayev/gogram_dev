package main

import (
	"context"
	"gogram/internal/app"
	"gogram/internal/config"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if err := run(); err != nil {
		log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
		log.Error("application stopped with error", "err", err)
		os.Exit(1)
	}
}

func run() error {

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.App.LogLevel,
	}))

	logger.Debug("debug message")
	logger.Info("server started")
	logger.Warn("something unusual")
	logger.Error("database connection failed")
	
	slog.SetDefault(logger)


	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	return app.Run(ctx, *cfg, logger)
}