package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"notification/config"
	"notification/server"
	"notification/service"
	"notification/service/kafka"

	"github.com/redis/go-redis/v9"
)

func InitializeServer(cfg config.Config, ctx context.Context) (
	*server.Server,
	*redis.Client,
	error,
) {

	// ----------------------------------------------------
	// REDIS
	// ----------------------------------------------------
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host + ":" + strconv.Itoa(cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, nil, err
	}

	// ----------------------------------------------------
	// DOMAIN SERVICE (Email/SMS/Push Logic)
	// ----------------------------------------------------
	notificationSvc := service.NewNotificationService()

	mainConsumer := kafka.NewMainConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.Topic,
		cfg.Kafka.GroupID,
		notificationSvc,
		cfg.Kafka.RetryTopic1,
	)
	go mainConsumer.Start(ctx)

	// RETRY-1 → retry-2
	retry1Consumer := kafka.NewRetry1Consumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.RetryTopic1,
		cfg.Kafka.GroupID+"-retry1",
		notificationSvc,
		cfg.Kafka.RetryTopic2,
	)
	go retry1Consumer.Start(ctx)

	// RETRY-2 → DLQ
	retry2Consumer := kafka.NewRetry2Consumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.RetryTopic2,
		cfg.Kafka.GroupID+"-retry2",
		notificationSvc,
		cfg.Kafka.DLQTopic,
	)
	go retry2Consumer.Start(ctx)

	// ----------------------------------------------------
	// HTTP SERVER (if you need dashboards / health-check)
	// ----------------------------------------------------
	return server.NewServer(), rdb, nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.DefaultConfig

	appServer, rdb, err := InitializeServer(cfg, ctx)
	if err != nil {
		panic("❌ Failed to initialize server: " + err.Error())
	}

	defer rdb.Close()

	appServer.Listen(ctx, cfg.Listen, nil)
}
