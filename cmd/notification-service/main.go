package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"

	"fiapx/notification-service/internal/application"
	"fiapx/notification-service/internal/config"
	"fiapx/notification-service/internal/infrastructure/messaging"
	"fiapx/notification-service/internal/infrastructure/postgres"
	"fiapx/notification-service/internal/infrastructure/smtp"
	"fiapx/notification-service/internal/interfaces/metrics"
)

const eventsQueue = "notification.video-events"

type uuidGenerator struct{}

func (uuidGenerator) NewID() string { return uuid.NewString() }

type utcClock struct{}

func (utcClock) Now() time.Time { return time.Now().UTC() }

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("notification-service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	repository, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer repository.Close()
	if err := repository.Migrate(ctx); err != nil {
		return err
	}

	broker := messaging.NewBroker(cfg.RabbitURL)
	defer broker.Close()
	if err := broker.DeclareTopology(messaging.QueueSpec{
		Name:        eventsQueue,
		RoutingKeys: []string{application.RoutingVideoFailed, application.RoutingVideoProcessed},
	}); err != nil {
		return err
	}

	registry := prometheus.NewRegistry()
	registry.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	smtpMailer, err := smtp.NewMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPFrom, cfg.SMTPUser, cfg.SMTPPassword)
	if err != nil {
		return err
	}
	mailer := metrics.NewInstrumentedMailer(smtpMailer, registry)
	notifyUser := application.NewNotifyUser(repository, mailer, uuidGenerator{}, utcClock{})

	server := &http.Server{Addr: cfg.MetricsAddr, Handler: metrics.Handler(registry), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("metrics server failed", "error", err)
		}
	}()
	defer func() { _ = server.Shutdown(context.Background()) }()

	slog.Info("notification-service consuming", "queue", eventsQueue)
	broker.Consume(ctx, eventsQueue, 10, notifyUser.Handle)
	return nil
}
