// Package broker provides a Redis Pub/Sub implementation of the Broker interface.
//
// ⚠️  Redis Pub/Sub is fire-and-forget:
//   - Messages published when no subscriber is connected are LOST
//   - No message persistence, no ack/nack, no consumer groups
//   - Best suited for: real-time notifications, cache invalidation, live dashboard updates
//
// For reliable event delivery (order.created → inventory deduct) use RabbitMQ, Kafka, or NATS.
// For real-time broadcast (dashboard WebSocket push) Redis Pub/Sub is a good fit.
package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	pkgbroker "github.com/your-org/nexora/internal/pkg/broker"
)

type redisPubSubBroker struct {
	client  *redis.Client
	logger  *zap.Logger
	cancels map[string]context.CancelFunc
	mu      sync.RWMutex
}

// NewRedisPubSubBroker creates a new Redis Pub/Sub broker.
// It reuses go-redis which is already a dependency (cache layer).
func NewRedisPubSubBroker(cfg pkgbroker.RedisPubSubConfig, logger *zap.Logger) (pkgbroker.Broker, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis (pub/sub): %w", err)
	}

	logger.Info("Connected to Redis Pub/Sub",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
	)

	return &redisPubSubBroker{
		client:  client,
		logger:  logger,
		cancels: make(map[string]context.CancelFunc),
	}, nil
}

// Publish publishes a message to a Redis channel.
// ⚠️  Fire-and-forget: if no subscriber is active the message is silently dropped.
func (r *redisPubSubBroker) Publish(ctx context.Context, msg *pkgbroker.Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("redis publish: marshal: %w", err)
	}
	return r.client.Publish(ctx, msg.Topic, data).Err()
}

// PublishBatch publishes multiple messages via a Redis pipeline.
func (r *redisPubSubBroker) PublishBatch(ctx context.Context, msgs []*pkgbroker.Message) error {
	pipe := r.client.Pipeline()
	for _, msg := range msgs {
		data, err := json.Marshal(msg)
		if err != nil {
			return fmt.Errorf("redis publish batch: marshal: %w", err)
		}
		pipe.Publish(ctx, msg.Topic, data)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// Subscribe listens to a Redis channel.
// ⚠️  Redis Pub/Sub has NO consumer groups — every active subscriber receives every message.
func (r *redisPubSubBroker) Subscribe(ctx context.Context, topic string, handler pkgbroker.MessageHandler) error {
	return r.SubscribeWithGroup(ctx, topic, "", handler)
}

// SubscribeWithGroup is the same as Subscribe for Redis — the group param is ignored.
func (r *redisPubSubBroker) SubscribeWithGroup(ctx context.Context, topic, _ string, handler pkgbroker.MessageHandler) error {
	r.mu.Lock()
	if cancel, ok := r.cancels[topic]; ok {
		cancel() // cancel previous subscription on same topic
	}
	subCtx, cancel := context.WithCancel(ctx)
	r.cancels[topic] = cancel
	r.mu.Unlock()

	pubsub := r.client.Subscribe(subCtx, topic)

	go func() {
		defer pubsub.Close()
		ch := pubsub.Channel()
		r.logger.Info("Redis Pub/Sub: subscribed", zap.String("topic", topic))

		for {
			select {
			case <-subCtx.Done():
				r.logger.Info("Redis Pub/Sub: unsubscribed", zap.String("topic", topic))
				return
			case redisMsg, ok := <-ch:
				if !ok {
					r.logger.Warn("Redis Pub/Sub: channel closed", zap.String("topic", topic))
					return
				}
				var msg pkgbroker.Message
				if err := json.Unmarshal([]byte(redisMsg.Payload), &msg); err != nil {
					r.logger.Error("Redis Pub/Sub: unmarshal error", zap.String("topic", topic), zap.Error(err))
					continue
				}
				// No ack/nack — if handler fails, message is lost
				if err := handler(subCtx, &msg); err != nil {
					r.logger.Error("Redis Pub/Sub: handler error", zap.String("topic", topic), zap.Error(err))
				}
			}
		}
	}()

	return nil
}

// Unsubscribe cancels the subscription for the given topic.
func (r *redisPubSubBroker) Unsubscribe(topic string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if cancel, ok := r.cancels[topic]; ok {
		cancel()
		delete(r.cancels, topic)
	}
	return nil
}

// Health pings Redis to verify the connection is alive.
func (r *redisPubSubBroker) Health(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Close cancels all subscriptions and closes the Redis client.
func (r *redisPubSubBroker) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, cancel := range r.cancels {
		cancel()
	}
	return r.client.Close()
}
