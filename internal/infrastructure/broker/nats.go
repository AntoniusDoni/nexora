package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	pkgbroker "github.com/your-org/nexora/internal/pkg/broker"
)

type natsBroker struct {
	conn   *nats.Conn
	js     nats.JetStreamContext
	logger *zap.Logger
	subs   map[string]*nats.Subscription
	mu     sync.RWMutex
}

func NewNATSBroker(cfg pkgbroker.NATSConfig, logger *zap.Logger) (pkgbroker.Broker, error) {
	timeout := cfg.ConnectTimeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	conn, err := nats.Connect(cfg.URL,
		nats.Name(cfg.ClientID),
		nats.Timeout(timeout),
		nats.ReconnectWait(2*time.Second),
		nats.MaxReconnects(-1),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}
	js, err := conn.JetStream()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}
	logger.Info("Connected to NATS", zap.String("url", cfg.URL))
	return &natsBroker{conn: conn, js: js, logger: logger, subs: make(map[string]*nats.Subscription)}, nil
}

func (n *natsBroker) Publish(_ context.Context, msg *pkgbroker.Message) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = n.js.Publish(msg.Topic, body)
	return err
}

func (n *natsBroker) PublishBatch(ctx context.Context, msgs []*pkgbroker.Message) error {
	for _, msg := range msgs {
		if err := n.Publish(ctx, msg); err != nil {
			return err
		}
	}
	return nil
}

func (n *natsBroker) Subscribe(ctx context.Context, topic string, handler pkgbroker.MessageHandler) error {
	return n.SubscribeWithGroup(ctx, topic, "", handler)
}

func (n *natsBroker) SubscribeWithGroup(ctx context.Context, topic, group string, handler pkgbroker.MessageHandler) error {
	cb := func(m *nats.Msg) {
		var msg pkgbroker.Message
		if err := json.Unmarshal(m.Data, &msg); err != nil {
			n.logger.Error("NATS: unmarshal error", zap.Error(err))
			if err := m.Nak(); err != nil {
				n.logger.Error("NATS: nak error", zap.Error(err))
			}
			return
		}
		if err := handler(ctx, &msg); err != nil {
			n.logger.Error("NATS: handler error", zap.String("topic", topic), zap.Error(err))
			if err := m.Nak(); err != nil {
				n.logger.Error("NATS: nak error", zap.Error(err))
			}
			return
		}
		if err := m.Ack(); err != nil {
			n.logger.Error("NATS: ack error", zap.Error(err))
		}
	}

	var (
		sub *nats.Subscription
		err error
	)
	if group != "" {
		sub, err = n.js.QueueSubscribe(topic, group, cb, nats.Durable(group))
	} else {
		sub, err = n.js.Subscribe(topic, cb)
	}
	if err != nil {
		return err
	}

	n.mu.Lock()
	n.subs[topic] = sub
	n.mu.Unlock()
	return nil
}

func (n *natsBroker) Unsubscribe(topic string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if sub, ok := n.subs[topic]; ok {
		if err := sub.Unsubscribe(); err != nil {
			return err
		}
		delete(n.subs, topic)
	}
	return nil
}

func (n *natsBroker) Health(_ context.Context) error {
	if !n.conn.IsConnected() {
		return fmt.Errorf("NATS not connected")
	}
	return nil
}

func (n *natsBroker) Close() error {
	n.conn.Close()
	return nil
}
