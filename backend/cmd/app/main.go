package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/vadyapan/techschool_test_level0/backend/config"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/cache"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/kafka_produce"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/postgres"
	"github.com/vadyapan/techschool_test_level0/backend/internal/controller/http"
	"github.com/vadyapan/techschool_test_level0/backend/internal/order/create_order"
	"github.com/vadyapan/techschool_test_level0/backend/internal/order/get_order"
	"github.com/vadyapan/techschool_test_level0/backend/pkg/httpserver"
	"github.com/vadyapan/techschool_test_level0/backend/pkg/logger"
)

func main() {
	c, err := config.InitConfig()
	if err != nil {
		panic(err)
	}

	logger.Init()

	err = AppRun(context.Background(), c)
	if err != nil {
		panic(err)
	}
}

func AppRun(ctx context.Context, c config.Config) error {
	// Postgres
	pgPool, err := postgres.New(ctx, c.Postgres)
	if err != nil {
		return fmt.Errorf("postgres.New: %w", err)
	}

	// Cache
	orderCache := cache.NewOrderCache(10)

	err = pgPool.LoadCacheFromDB(ctx, orderCache)
	if err != nil {
		return fmt.Errorf("pgPool.LoadCacheFromDB: %w", err)
	}

	// Kafka producer
	kafkaProducer, err := kafka_produce.NewProducer(c.KafkaProducer)
	if err != nil {
		log.Fatal(err)
	}

	// Create order usecase
	create_order.New(pgPool, kafkaProducer)
	createOrdersConsumer := create_order.NewConsumer(c.CreateOrderConsumer, pgPool, orderCache)

	// Get order usecase
	get_order.New(pgPool, orderCache)

	// HTTP server
	router := http.Router()
	httpServer := httpserver.New(router, c.HTTP)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := httpServer.Run(); err != nil {
			log.Errorf("http server stopped: %v", err)
		}
	}()

	<-stop
	log.Info("shutting down application...")

	ctxShutdown, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctxShutdown); err != nil {
		log.Errorf("failed to shutdown http server: %v", err)
	}

	createOrdersConsumer.Close()
	kafkaProducer.Close()
	pgPool.Close()

	return nil
}
