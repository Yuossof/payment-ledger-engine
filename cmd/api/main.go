package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Yuossof/internal/config"
	"github.com/Yuossof/internal/db"
	dbInfra "github.com/Yuossof/internal/infra/db"
	rabbitmq "github.com/Yuossof/internal/infra/rabbitMQ"
	"github.com/Yuossof/internal/pkg/token"
	"github.com/Yuossof/internal/server"
	"github.com/Yuossof/internal/workers/outbox"
)

func main() {

	cfg := config.Load()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	pool, err := dbInfra.NewConnection(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to postgres", "error", err)
		return
	}

	queries := db.New(pool)

	tokens, err := token.NewManager(cfg.JWTSecret)
	if err != nil {
		slog.Error("failed to initialize token manager", "error", err)
		return
	}

	dependencies, err := server.NewDependencies(cfg, queries, pool, tokens)
	if err != nil {
		slog.Error("failed to initialize server dependencies", "error", err)
		return
	}

	rabbitmq.NewRabbitMQConnection()
	clinet := rabbitmq.RabbitMQClient

	outboxWorker := outbox.NewOutboxWorker(queries, clinet)

	errCh := make(chan error, 2)

	go func() {
		errCh <- outboxWorker.Run(ctx)
	}()

	server := server.New(cfg, dependencies, tokens)
	go func() {
		errCh <- server.Start()
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil {
			slog.Error("component stopped unexpectedly", "error", err)
		}
		stop()
	}

}
