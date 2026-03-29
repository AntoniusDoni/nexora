package broker

import (
	"fmt"

	"go.uber.org/zap"

	pkgbroker "github.com/your-org/nexora/internal/pkg/broker"
)

// NewBroker creates a Broker implementation based on config type (Factory Pattern).
// Change config.broker.type to swap brokers — no business logic changes needed.
func NewBroker(cfg pkgbroker.Config, logger *zap.Logger) (pkgbroker.Broker, error) {
	switch cfg.Type {
	case pkgbroker.BrokerTypeRabbitMQ:
		return NewRabbitMQBroker(cfg.RabbitMQ, logger)
	case pkgbroker.BrokerTypeKafka:
		return NewKafkaBroker(cfg.Kafka, logger)
	case pkgbroker.BrokerTypeNATS:
		return NewNATSBroker(cfg.NATS, logger)
	case pkgbroker.BrokerTypeRedis:
		return NewRedisPubSubBroker(cfg.Redis, logger)
	default:
		return nil, fmt.Errorf("unsupported broker type: %q (supported: rabbitmq, kafka, nats, redis)", cfg.Type)
	}
}
