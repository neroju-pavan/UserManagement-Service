package main

import (
	"context"
	"fmt"

	"gateway/config"
	usersDatasrc "gateway/datasource/client"
	"gateway/handler"

	"gateway/http"
	kafka "gateway/kafka/producer"
	auth "gateway/service"

	// userdata "gateway/datasource/api"
	"log"
	"os"

	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"
)

func InitializeServer(config config.Config, ctx context.Context) (*http.Server, error) {

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.Redis.Host, config.Redis.Port),
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("failed to connect to redis: %v", err)
		return nil, err
	}
	//iniliaze kafka producer
	prod := kafka.NewKafkaNotificationProducer(config.Kafka.Brokers, config.Kafka.Topic)
	//initialize data sources
	userDS := usersDatasrc.NewUserDataSource(config.Hosts.US)

	//services
	authSvc := auth.NewAuthService(userDS, rdb, config.JWT, prod)
	authorize := auth.NewAuthorizeService(rdb, userDS)
	userSvc := auth.NewUserService(userDS)
	//handlers
	authHandler := handler.NewAuthHandler(authSvc)
	userHandler := handler.NewUserHandler(userSvc)
	appserver := http.NewServer(config, authHandler, userHandler, authSvc, authorize)
	return appserver, nil

}

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	//if load sucess send yaml
	//else defalutl

	cfg := config.DefaultConfig
	log.Println("initilaizng server")
	appserver, err := InitializeServer(cfg, ctx)
	if err != nil {
		log.Printf("failed ")
		return
	}
	go func() {
		<-ctx.Done()
		log.Println("Graceful shutdown initiated...")
	}()

	log.Printf("initialized on port %s", cfg.Listen)
	if err = appserver.Listen(ctx, cfg.Listen); err != nil {
		log.Println("error while connecting to server")
	}
}
