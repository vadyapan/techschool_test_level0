package create_order

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	log "github.com/sirupsen/logrus"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/cache"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/postgres"
	"github.com/vadyapan/techschool_test_level0/backend/internal/domain"
)

type Config struct {
	Addr  []string `envconfig:"KAFKA_READER_ADDR"     required:"true"`
	Topic string   `default:"my-topic"  envconfig:"KAFKA_READER_TOPIC"`
	Group string   `default:"my-group"  envconfig:"KAFKA_READER_GROUP"`
}
type Consumer struct {
	config   Config
	db       *postgres.Pool
	consumer *kafka.Consumer
	cache    *cache.OrderCache
	stop     context.CancelFunc
	done     chan struct{}
}

func NewConsumer(c Config, db *postgres.Pool, cache *cache.OrderCache) *Consumer {
	cfg := &kafka.ConfigMap{
		"bootstrap.servers": strings.Join(c.Addr, ","),
		"group.id":          c.Group,
		"auto.offset.reset": "smallest",
	}

	newCsr, err := kafka.NewConsumer(cfg)
	if err != nil {
		log.Infof("error with new consumer: %w", err)
	}

	if err = newCsr.Subscribe(c.Topic, nil); err != nil {
		log.Infof("error with subscribe: %w", err)
	}

	ctx, stop := context.WithCancel(context.Background())

	consumer := &Consumer{
		config:   c,
		db:       db,
		consumer: newCsr,
		cache:    cache,
		stop:     stop,
		done:     make(chan struct{}),
	}

	go consumer.run(ctx)

	return consumer
}

func (c *Consumer) run(ctx context.Context) {
	log.Warn("kafka consumer: started")
	defer func() {
		close(c.done)
		log.Warn("kafka consumer: stopped")
	}()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			ev := c.consumer.Poll(100)
			if ev == nil {
				continue
			}

			switch e := ev.(type) {
			case *kafka.Message:
				var order domain.Order
				if err := json.Unmarshal(e.Value, &order); err != nil {
					log.Errorf("json unmarshal error: %v", err)
					continue
				}

				if err := c.db.InsertOrder(ctx, order); err != nil {
					log.Errorf("failed to insert order %s to DB: %v", order.OrderUID, err)
					continue
				}

				c.cache.Set(order)
				log.Infof("successfully inserted order %s to DB", order.OrderUID)

			case kafka.Error:
				log.Errorf("kafka error: %v", e)
			default:
			}
		}
	}
}

func (c *Consumer) Close() {
	log.Warn("kafka consumer: closing")

	c.stop()

	if err := c.consumer.Close(); err != nil {
		log.Errorf("kafka consumer: close error: %v", err)
	}

	<-c.done

	log.Warn("kafka consumer: closed")
}
