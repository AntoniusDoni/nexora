package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"

	pkgbroker "github.com/your-org/nexora/internal/pkg/broker"
)

type rabbitMQBroker struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	logger  *zap.Logger
	url     string
	mu      sync.RWMutex
}

func NewRabbitMQBroker(cfg pkgbroker.RabbitMQConfig, logger *zap.Logger) (pkgbroker.Broker, error) {
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.VHost,
	)

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	if err := ch.ExchangeDeclare("domain.events", "topic", true, false, false, false, nil); err != nil {
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	b := &rabbitMQBroker{conn: conn, channel: ch, logger: logger, url: url}
	go b.handleReconnect()

	logger.Info("Connected to RabbitMQ", zap.String("host", cfg.Host), zap.Int("port", cfg.Port))
	return b, nil
}

func (r *rabbitMQBroker) Publish(ctx context.Context, msg *pkgbroker.Message) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	return r.channel.PublishWithContext(ctx, "domain.events", msg.Topic, false, false,
		amqp.Publishing{
			ContentType:  msg.ContentType,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Unix(msg.Timestamp, 0),
			MessageId:    msg.ID,
			Body:         body,
		},
	)
}

func (r *rabbitMQBroker) PublishBatch(ctx context.Context, msgs []*pkgbroker.Message) error {
	for _, msg := range msgs {
		if err := r.Publish(ctx, msg); err != nil {
			return err
		}
	}
	return nil
}

func (r *rabbitMQBroker) Subscribe(ctx context.Context, topic string, handler pkgbroker.MessageHandler) error {
	return r.SubscribeWithGroup(ctx, topic, "", handler)
}

func (r *rabbitMQBroker) SubscribeWithGroup(ctx context.Context, topic, group string, handler pkgbroker.MessageHandler) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	queueName := topic
	if group != "" {
		queueName = fmt.Sprintf("%s.%s", topic, group)
	}

	if _, err := r.channel.QueueDeclare(queueName, true, false, false, false, nil); err != nil {
		return err
	}
	if err := r.channel.QueueBind(queueName, topic, "domain.events", false, nil); err != nil {
		return err
	}

	deliveries, err := r.channel.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	go func() {
		for m := range deliveries {
			var brokerMsg pkgbroker.Message
			if err := json.Unmarshal(m.Body, &brokerMsg); err != nil {
				r.logger.Error("Failed to unmarshal RabbitMQ message", zap.Error(err))
				if err := m.Nack(false, true); err != nil {
					r.logger.Error("Failed to nack message", zap.Error(err))
				}
				continue
			}
			if err := handler(ctx, &brokerMsg); err != nil {
				r.logger.Error("Failed to handle message", zap.String("topic", topic), zap.Error(err))
				if err := m.Nack(false, true); err != nil {
					r.logger.Error("Failed to nack message", zap.Error(err))
				}
				continue
			}
			if err := m.Ack(false); err != nil {
				r.logger.Error("Failed to ack message", zap.Error(err))
			}
		}
	}()

	return nil
}

func (r *rabbitMQBroker) Unsubscribe(_ string) error { return nil }

func (r *rabbitMQBroker) Health(_ context.Context) error {
	if r.conn.IsClosed() {
		return fmt.Errorf("rabbitmq connection is closed")
	}
	return nil
}

func (r *rabbitMQBroker) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}

func (r *rabbitMQBroker) handleReconnect() {
	for {
		reason, ok := <-r.conn.NotifyClose(make(chan *amqp.Error))
		if !ok {
			return
		}
		r.logger.Error("RabbitMQ connection lost, reconnecting...", zap.Error(reason))
		for {
			time.Sleep(5 * time.Second)
			conn, err := amqp.Dial(r.url)
			if err != nil {
				r.logger.Error("Reconnect failed", zap.Error(err))
				continue
			}
			ch, err := conn.Channel()
			if err != nil {
				conn.Close()
				continue
			}
			r.mu.Lock()
			r.conn = conn
			r.channel = ch
			r.mu.Unlock()
			r.logger.Info("Reconnected to RabbitMQ")
			break
		}
	}
}
