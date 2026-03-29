package broker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	pkgbroker "github.com/your-org/nexora/internal/pkg/broker"
)

type kafkaBroker struct {
	producer sarama.SyncProducer
	consumer sarama.ConsumerGroup
	logger   *zap.Logger
	cfg      pkgbroker.KafkaConfig
}

func NewKafkaBroker(cfg pkgbroker.KafkaConfig, logger *zap.Logger) (pkgbroker.Broker, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 3
	config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	config.ClientID = cfg.ClientID

	if cfg.SASL.Enabled {
		config.Net.SASL.Enable = true
		config.Net.SASL.User = cfg.SASL.Username
		config.Net.SASL.Password = cfg.SASL.Password
		config.Net.SASL.Mechanism = sarama.SASLMechanism(cfg.SASL.Mechanism)
	}

	producer, err := sarama.NewSyncProducer(cfg.Brokers, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	consumer, err := sarama.NewConsumerGroup(cfg.Brokers, cfg.ConsumerGroup, config)
	if err != nil {
		producer.Close()
		return nil, fmt.Errorf("failed to create Kafka consumer group: %w", err)
	}

	logger.Info("Connected to Kafka", zap.Strings("brokers", cfg.Brokers))
	return &kafkaBroker{producer: producer, consumer: consumer, logger: logger, cfg: cfg}, nil
}

func (k *kafkaBroker) Publish(_ context.Context, msg *pkgbroker.Message) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, _, err = k.producer.SendMessage(&sarama.ProducerMessage{
		Topic: msg.Topic,
		Key:   sarama.StringEncoder(msg.Key),
		Value: sarama.ByteEncoder(body),
	})
	return err
}

func (k *kafkaBroker) PublishBatch(_ context.Context, msgs []*pkgbroker.Message) error {
	kafkaMsgs := make([]*sarama.ProducerMessage, 0, len(msgs))
	for _, msg := range msgs {
		body, err := json.Marshal(msg)
		if err != nil {
			return err
		}
		kafkaMsgs = append(kafkaMsgs, &sarama.ProducerMessage{
			Topic: msg.Topic,
			Key:   sarama.StringEncoder(msg.Key),
			Value: sarama.ByteEncoder(body),
		})
	}
	return k.producer.SendMessages(kafkaMsgs)
}

func (k *kafkaBroker) Subscribe(ctx context.Context, topic string, handler pkgbroker.MessageHandler) error {
	return k.SubscribeWithGroup(ctx, topic, k.cfg.ConsumerGroup, handler)
}

func (k *kafkaBroker) SubscribeWithGroup(ctx context.Context, topic, _ string, handler pkgbroker.MessageHandler) error {
	h := &kafkaConsumerGroupHandler{handler: handler, logger: k.logger}
	go func() {
		for {
			if err := k.consumer.Consume(ctx, []string{topic}, h); err != nil {
				k.logger.Error("Kafka consumer error", zap.Error(err))
			}
			if ctx.Err() != nil {
				return
			}
		}
	}()
	return nil
}

func (k *kafkaBroker) Unsubscribe(_ string) error { return nil }

func (k *kafkaBroker) Health(_ context.Context) error { return nil }

func (k *kafkaBroker) Close() error {
	if err := k.producer.Close(); err != nil {
		return err
	}
	return k.consumer.Close()
}

// kafkaConsumerGroupHandler implements sarama.ConsumerGroupHandler
type kafkaConsumerGroupHandler struct {
	handler pkgbroker.MessageHandler
	logger  *zap.Logger
}

func (h *kafkaConsumerGroupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (h *kafkaConsumerGroupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *kafkaConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var brokerMsg pkgbroker.Message
		if err := json.Unmarshal(msg.Value, &brokerMsg); err != nil {
			h.logger.Error("Failed to unmarshal Kafka message", zap.Error(err))
			continue
		}

		if err := h.handler(context.Background(), &brokerMsg); err != nil {
			h.logger.Error("Failed to handle Kafka message", zap.Error(err))
			continue
		}
		session.MarkMessage(msg, "")
	}
	return nil
}
