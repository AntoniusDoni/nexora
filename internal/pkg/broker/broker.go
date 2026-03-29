package broker

import "context"

// Message represents a message to be published or received
type Message struct {
	ID          string            `json:"id"`
	Topic       string            `json:"topic"`
	Key         string            `json:"key,omitempty"` // For Kafka partitioning
	Payload     []byte            `json:"payload"`
	Headers     map[string]string `json:"headers,omitempty"`
	Timestamp   int64             `json:"timestamp"`
	ContentType string            `json:"content_type"`
}

// MessageHandler processes a received message
type MessageHandler func(ctx context.Context, msg *Message) error

// Publisher defines the interface for publishing messages
type Publisher interface {
	Publish(ctx context.Context, msg *Message) error
	PublishBatch(ctx context.Context, msgs []*Message) error
	Close() error
}

// Subscriber defines the interface for subscribing to messages
type Subscriber interface {
	Subscribe(ctx context.Context, topic string, handler MessageHandler) error
	SubscribeWithGroup(ctx context.Context, topic, group string, handler MessageHandler) error
	Unsubscribe(topic string) error
	Close() error
}

// Broker combines Publisher and Subscriber
type Broker interface {
	Publisher
	Subscriber
	Health(ctx context.Context) error
}

// BrokerType represents supported message broker types
type BrokerType string

const (
	BrokerTypeRabbitMQ BrokerType = "rabbitmq"
	BrokerTypeKafka    BrokerType = "kafka"
	BrokerTypeNATS     BrokerType = "nats"
	BrokerTypeRedis    BrokerType = "redis" // Redis Pub/Sub
)
