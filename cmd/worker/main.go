package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"

	"slogger/internal/config"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/rabbitmq"
	"slogger/pkg/foundation/app"
	"slogger/pkg/foundation/dispatcher"
	"slogger/pkg/foundation/events"
	"slogger/pkg/foundation/logging"
)

const workerShutdownTimeout = 30 * time.Second

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	application := app.InitApp()

	rmqCfg := config.Get().Rabbitmq()
	rmqConn := rabbitmq.Get()
	publisher := rabbitmq.NewPublisher(rmqConn)

	failedJobsLog, err := logging.NewDailyFileLogger(
		rmqCfg.FailedJobsLogDir(),
		rmqCfg.FailedJobsLogKeepDays(),
	)
	if err != nil {
		slog.Error("Failed to initialize failed jobs daily logger", "error", err)
		os.Exit(1)
	}

	bus := newEventBus()
	registry, err := newJobRegistry(rmqCfg)
	if err != nil {
		slog.Error("Failed to register worker jobs", "error", err)
		os.Exit(1)
	}

	_ = dispatcher.NewAppDispatcher(bus, registry, publisher)

	consumer := newConsumer(
		rmqConn,
		publisher,
		registry,
		rmqCfg,
		rabbitmq.WithFailedJobsLogger(failedJobsLog.Logger()),
	)

	runErr := application.RunWithTimeout(
		workerShutdownTimeout,
		func(ctx context.Context) error {
			return consumer.Run(ctx)
		},
	)

	pubCloseErr := publisher.Close()
	if pubCloseErr != nil {
		slog.Error("failed to close RabbitMQ publisher", "error", pubCloseErr)
	}

	rmqCloseErr := rmqConn.Close()
	if rmqCloseErr != nil {
		slog.Error("failed to close RabbitMQ connection", "error", rmqCloseErr)
	}

	failedLogCloseErr := failedJobsLog.Close()
	if failedLogCloseErr != nil {
		slog.Error("failed to close failed jobs logger", "error", failedLogCloseErr)
	}

	mysqlCloseErr := mysql.Get().Close()
	if mysqlCloseErr != nil {
		slog.Error("failed to close MySQL connection", "error", mysqlCloseErr)
	}

	if err := errors.Join(runErr, pubCloseErr, rmqCloseErr, failedLogCloseErr, mysqlCloseErr); err != nil {
		os.Exit(1)
	}
}

func newEventBus(modules ...events.Module) *events.Bus {
	bus := events.NewBus()
	bus.Register(modules...)
	bus.Freeze()

	return bus
}

func newJobRegistry(cfg config.RabbitmqConfig, modules ...dispatcher.JobModule) (*dispatcher.JobRegistry, error) {
	registry := dispatcher.NewJobRegistry(cfg.QueueNames()...)

	if err := registry.Register(modules...); err != nil {
		return nil, err
	}

	return registry, nil
}

func newConsumer(
	conn *rabbitmq.Connection,
	publisher *rabbitmq.Publisher,
	registry *dispatcher.JobRegistry,
	cfg config.RabbitmqConfig,
	opts ...rabbitmq.ConsumerOption,
) *rabbitmq.Consumer {
	queueConfigs := make([]*rabbitmq.QueueConsumerConfig, 0, len(cfg.Queues()))
	for _, q := range cfg.Queues() {
		queueConfigs = append(queueConfigs, rabbitmq.NewQueueConsumerConfig(
			q.Name(),
			q.Concurrency(),
			cfg.Prefetch(),
		))
	}

	return rabbitmq.NewConsumer(conn, publisher, registry, queueConfigs, opts...)
}
