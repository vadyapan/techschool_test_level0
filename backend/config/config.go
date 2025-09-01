package config

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/kafka_produce"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/postgres"
	"github.com/vadyapan/techschool_test_level0/backend/internal/order/create_order"
	"github.com/vadyapan/techschool_test_level0/backend/pkg/httpserver"
)

type App struct {
	Name    string `envconfig:"APP_NAME"    required:"true"`
	Version string `envconfig:"APP_VERSION" required:"true"`
}

type Config struct {
	App                 App
	HTTP                httpserver.Config
	Postgres            postgres.Config
	KafkaProducer       kafka_produce.Config
	CreateOrderConsumer create_order.Config
}

func InitConfig() (Config, error) {
	var config Config

	err := godotenv.Load(".env")
	if err != nil {
		return config, fmt.Errorf("godotenv.Load: %w", err)
	}

	err = envconfig.Process("", &config)
	if err != nil {
		return config, fmt.Errorf("envconfig.Process: %w", err)
	}

	return config, nil
}
