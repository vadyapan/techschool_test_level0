package kafka_produce

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	log "github.com/sirupsen/logrus"
	"github.com/vadyapan/techschool_test_level0/backend/internal/domain"
)

const (
	flushTimeout   = 5000
	retryBackoffMs = 1000
)

var (
	errDeliveryFailed = errors.New("kafka delivery failed")
)

type Config struct {
	Addr        []string `envconfig:"KAFKA_WRITER_ADDR" required:"true"`
	Topic       string   `envconfig:"KAFKA_WRITER_TOPIC"`
	DLQTopic    string   `default:"orders-dlq" envconfig:"KAFKA_DLQ_TOPIC"`
	MaxAttempts int      `default:"10" envconfig:"KAFKA_MAX_ATTEMPTS"`
}

type Producer struct {
	config   Config
	producer *kafka.Producer
}

type Message struct {
	domain.Order
	AttemptCount int    `json:"attempt_count,omitempty"`
	ErrorReason  string `json:"error_reason,omitempty"`
	Timestamp    string `json:"timestamp,omitempty"`
}

func NewProducer(c Config) (*Producer, error) {
	cfg := &kafka.ConfigMap{
		"bootstrap.servers":        strings.Join(c.Addr, ","),
		"message.send.max.retries": c.MaxAttempts,
		"retry.backoff.ms":         retryBackoffMs,
		"enable.idempotence":       true,
	}

	p, err := kafka.NewProducer(cfg)
	if err != nil {
		return nil, fmt.Errorf("error with new producer: %w", err)
	}

	go func() {
		for e := range p.Events() {
			switch ev := e.(type) {
			case *kafka.Message:
				if ev.TopicPartition.Error != nil {
					log.Errorf("Delivery failed for message %s: %v",
						string(ev.Key), ev.TopicPartition.Error)
				} else {
					log.Infof("Successfully delivered message %s to %v",
						string(ev.Key), ev.TopicPartition)
				}
			case kafka.Error:
				log.Errorf("Kafka error: %v", ev)
			}
		}
	}()

	return &Producer{
		config:   c,
		producer: p,
	}, nil
}

func (p *Producer) Produce(msg Message) error {
	return p.produceWithRetry(msg, 0)
}

func (p *Producer) produceWithRetry(msg Message, attempt int) error {
	msg.AttemptCount = attempt + 1
	msg.Timestamp = time.Now().Format(time.RFC3339)

	data, err := json.Marshal(msg)
	if err != nil {
		return p.sendToDLQ(msg, "marshal_error", err.Error())
	}

	kafkaMsg := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &p.config.Topic,
			Partition: kafka.PartitionAny,
		},
		Key:   []byte(msg.OrderUID),
		Value: data,
		Headers: []kafka.Header{
			{Key: "attempt", Value: []byte(fmt.Sprintf("%d", attempt+1))},
			{Key: "produced_at", Value: []byte(time.Now().Format(time.RFC3339))},
		},
	}

	deliveryChan := make(chan kafka.Event, 1)
	defer close(deliveryChan)

	if err := p.producer.Produce(kafkaMsg, deliveryChan); err != nil {
		log.Errorf("Failed to produce message %s: %v", msg.OrderUID, err)
		return p.handleProduceError(msg, err, attempt)
	}

	return p.handleDeliveryReport(deliveryChan, msg, attempt)
}

func (p *Producer) handleDeliveryReport(deliveryChan chan kafka.Event, msg Message, attempt int) error {
	e := <-deliveryChan

	switch ev := e.(type) {
	case *kafka.Message:
		if ev.TopicPartition.Error != nil {
			log.Warnf("Delivery failed for message %s (attempt %d): %v",
				msg.OrderUID, attempt+1, ev.TopicPartition.Error)

			if attempt+1 < p.config.MaxAttempts {
				backoff := time.Duration((attempt+1)*retryBackoffMs) * time.Millisecond
				time.Sleep(backoff)
				return p.produceWithRetry(msg, attempt+1)
			} else {
				return p.sendToDLQ(msg, "delivery_failed", ev.TopicPartition.Error.Error())
			}
		}
		return nil

	case kafka.Error:
		log.Errorf("Kafka error for message %s: %v", msg.OrderUID, ev)
		if attempt+1 < p.config.MaxAttempts {
			backoff := time.Duration((attempt+1)*retryBackoffMs) * time.Millisecond
			time.Sleep(backoff)
			return p.produceWithRetry(msg, attempt+1)
		}
		return p.sendToDLQ(msg, "kafka_error", ev.Error())

	default:
		log.Warnf("Unknown event type for message %s: %T", msg.OrderUID, ev)
		if attempt+1 < p.config.MaxAttempts {
			return p.produceWithRetry(msg, attempt+1)
		}
		return p.sendToDLQ(msg, "unknown_error", "unknown event type received")
	}
}

func (p *Producer) handleProduceError(msg Message, err error, attempt int) error {
	if attempt+1 < p.config.MaxAttempts {
		backoff := time.Duration((attempt+1)*retryBackoffMs) * time.Millisecond
		time.Sleep(backoff)
		return p.produceWithRetry(msg, attempt+1)
	}
	return p.sendToDLQ(msg, "produce_error", err.Error())
}

func (p *Producer) sendToDLQ(msg Message, errorType, errorDetails string) error {
	dlqMsg := Message{
		Order:        msg.Order,
		AttemptCount: msg.AttemptCount,
		ErrorReason:  fmt.Sprintf("%s: %s", errorType, errorDetails),
		Timestamp:    time.Now().Format(time.RFC3339),
	}

	dlqData, err := json.Marshal(dlqMsg)
	if err != nil {
		log.Errorf("Failed to marshal DLQ message %s: %v", msg.OrderUID, err)
		return err
	}

	dlqKafkaMsg := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &p.config.DLQTopic,
			Partition: kafka.PartitionAny,
		},
		Key:   []byte(msg.OrderUID),
		Value: dlqData,
		Headers: []kafka.Header{
			{Key: "error_type", Value: []byte(errorType)},
			{Key: "original_topic", Value: []byte(p.config.Topic)},
			{Key: "final_attempt", Value: []byte(fmt.Sprintf("%d", msg.AttemptCount))},
			{Key: "dlq_timestamp", Value: []byte(time.Now().Format(time.RFC3339))},
		},
	}

	dlqChan := make(chan kafka.Event, 1)
	defer close(dlqChan)

	if err := p.producer.Produce(dlqKafkaMsg, dlqChan); err != nil {
		log.Errorf("Failed to send message %s to DLQ: %v", msg.OrderUID, err)
		return err
	}

	dlqEvent := <-dlqChan
	if msg, ok := dlqEvent.(*kafka.Message); ok && msg.TopicPartition.Error != nil {
		log.Errorf("DLQ delivery failed for message %s: %v", msg.Key, msg.TopicPartition.Error)
		return errDeliveryFailed
	}

	log.Warnf("Message %s sent to DLQ topic %s after %d attempts",
		msg.OrderUID, p.config.DLQTopic, msg.AttemptCount)

	p.notifyDLQEvent(msg.OrderUID, errorType, errorDetails)

	return nil
}

func (p *Producer) notifyDLQEvent(orderUID, errorType, errorDetails string) {
	log.Errorf("DLQ_NOTIFICATION: Order %s failed with error %s: %s",
		orderUID, errorType, errorDetails)
}

func (p *Producer) CreateDLQConsumer(groupID string) (*kafka.Consumer, error) {
	config := &kafka.ConfigMap{
		"bootstrap.servers": strings.Join(p.config.Addr, ","),
		"group.id":          groupID,
		"auto.offset.reset": "earliest",
	}

	consumer, err := kafka.NewConsumer(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create DLQ consumer: %w", err)
	}

	if err := consumer.Subscribe(p.config.DLQTopic, nil); err != nil {
		return nil, fmt.Errorf("failed to subscribe to DLQ topic: %w", err)
	}

	return consumer, nil
}

func (p *Producer) RetryFromDLQ(msg *kafka.Message) error {
	var dlqMsg Message
	if err := json.Unmarshal(msg.Value, &dlqMsg); err != nil {
		return fmt.Errorf("failed to unmarshal DLQ message: %w", err)
	}

	dlqMsg.AttemptCount = 0
	dlqMsg.ErrorReason = ""

	return p.Produce(dlqMsg)
}

func (p *Producer) Close() {
	p.producer.Flush(flushTimeout)
	p.producer.Close()
}
