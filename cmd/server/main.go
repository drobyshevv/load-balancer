package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/drobyshevv/load-balancer/internal/app"
	"github.com/drobyshevv/load-balancer/internal/config"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		panic(err)
	}

	log := setupLogger()

	a, err := app.NewApp(log, cfg)
	if err != nil {
		panic(err)
	}

	sig, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := a.Run(sig); err != nil {
		log.Error("application stopped with error", "err", err)
		os.Exit(1)
	}
}

func setupLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
}
