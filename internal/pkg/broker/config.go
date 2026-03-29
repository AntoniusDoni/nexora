package broker

import "time"

// Config is the top-level broker configuration
type Config struct {
	Type     BrokerType        `mapstructure:"type"` // rabbitmq | kafka | nats | redis
	RabbitMQ RabbitMQConfig    `mapstructure:"rabbitmq"`
	Kafka    KafkaConfig       `mapstructure:"kafka"`
	NATS     NATSConfig        `mapstructure:"nats"`
	Redis    RedisPubSubConfig `mapstructure:"redis"`
}

// RabbitMQConfig holds RabbitMQ connection settings
type RabbitMQConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	VHost    string `mapstructure:"vhost"`
}

// KafkaConfig holds Kafka connection settings
type KafkaConfig struct {
	Brokers       []string   `mapstructure:"brokers"`
	ClientID      string     `mapstructure:"client_id"`
	ConsumerGroup string     `mapstructure:"consumer_group"`
	SASL          SASLConfig `mapstructure:"sasl"`
}

// SASLConfig holds SASL auth settings for Kafka
type SASLConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	Mechanism string `mapstructure:"mechanism"` // PLAIN, SCRAM-SHA-256, SCRAM-SHA-512
	Username  string `mapstructure:"username"`
	Password  string `mapstructure:"password"`
}

// NATSConfig holds NATS connection settings
type NATSConfig struct {
	URL            string        `mapstructure:"url"`
	ClusterID      string        `mapstructure:"cluster_id"`
	ClientID       string        `mapstructure:"client_id"`
	ConnectTimeout time.Duration `mapstructure:"connect_timeout"`
}

// RedisPubSubConfig holds Redis Pub/Sub connection settings
// Note: uses the same Redis instance as the cache, or a separate one
type RedisPubSubConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}
