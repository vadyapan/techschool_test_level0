package create_order

import (
	"context"

	log "github.com/sirupsen/logrus"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/kafka_produce"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/postgres"
	"github.com/vadyapan/techschool_test_level0/backend/internal/domain"
)

type Kafka interface {
	Produce(msg kafka_produce.Message) error
}

type Postgres interface {
	InsertOrder(ctx context.Context, order domain.Order) error
}

type Usecase struct {
	postgres Postgres
	kafka    Kafka
}

func New(postgres *postgres.Pool, kafka *kafka_produce.Producer) *Usecase {
	for range 11 {
		kafkaMsg := kafka_produce.Message{
			Order: domain.NewOrder(),
		}

		if err := kafka.Produce(kafkaMsg); err != nil {
			log.Error(err)
		}
	}

	return &Usecase{
		postgres: postgres,
		kafka:    kafka,
	}
}
