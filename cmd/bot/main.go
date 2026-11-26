package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bakery_bot/internal/config"
	"bakery_bot/internal/pkg/sl"
	"bakery_bot/internal/services/delivery"
	"bakery_bot/internal/services/exchange"
	"bakery_bot/internal/services/processor"
	"bakery_bot/internal/storage/postgres"
	transport "bakery_bot/internal/transport/http"
	"bakery_bot/migrations"
)

const shutdownTimeout = 5 * time.Second

func main() {
	cfg := config.MustLoad()
	log := sl.SetupLogger(cfg.Env)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, log, cfg); err != nil {
		log.Error("bot stopped", sl.Error(err))
		os.Exit(1)
	}
	log.Info("bot stopped")
}

func run(ctx context.Context, log *slog.Logger, cfg *config.Config) error {
	db, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer db.Pool.Close()

	if err := migrations.Apply(ctx, db.Pool); err != nil {
		return err
	}

	files, err := exchange.New(cfg.Folders)
	if err != nil {
		return err
	}

	deliveries := delivery.New(db, postgres.NewDeliveries(db), postgres.NewHistory(db), postgres.NewTasks(db))

	done := make(chan struct{})
	go func() {
		defer close(done)
		processor.New(log, files, deliveries).Run(ctx, cfg.PollInterval)
	}()

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           transport.NewRouter(log, deliveries),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Info("bot started", "addr", cfg.HTTPAddr, "inbound", cfg.Folders.Inbound)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	<-done

	return nil
}
