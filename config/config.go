package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	HTTP     HTTPConfig     `yaml:"http"`
	Postgres PostgresConfig `yaml:"postgres"`
	Kafka    KafkaConfig    `yaml:"kafka"`
	Redpanda RedpandaConfig `yaml:"redpanda"`
	NATS     NATSConfig     `yaml:"nats"`
}

type HTTPConfig struct {
	Port string `yaml:"port"`
}

type PostgresConfig struct {
	DSN string `yaml:"dsn"`
}

type KafkaConfig struct {
	Brokers    []string `yaml:"brokers"`
	GroupID    string   `yaml:"groupID"`
	OrderTopic string   `yaml:"orderTopic"`
}

type RedpandaConfig struct {
	Brokers     []string `yaml:"brokers"`
	RewardTopic string   `yaml:"rewardTopic"`
}

type NATSConfig struct {
	URL           string `yaml:"url"`
	QueueGroup    string `yaml:"queue_group"`
	OrderSubject  string `yaml:"order_subject"`
	RewardSubject string `yaml:"reward_subject"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if v := os.Getenv("HTTP_PORT"); v != "" {
		cfg.HTTP.Port = v
	}
	if v := os.Getenv("POSTGRES_DSN"); v != "" {
		cfg.Postgres.DSN = v
	}
	if v := os.Getenv("NATS_URL"); v != "" {
		cfg.NATS.URL = v
	}
	if v := os.Getenv("NATS_QUEUE_GROUP"); v != "" {
		cfg.NATS.QueueGroup = v
	}
	if v := os.Getenv("NATS_ORDER_SUBJECT"); v != "" {
		cfg.NATS.OrderSubject = v
	}
	if v := os.Getenv("NATS_REWARD_SUBJECT"); v != "" {
		cfg.NATS.RewardSubject = v
	}

	if cfg.NATS.URL == "" {
		cfg.NATS.URL = "nats://localhost:4222"
	}
	if cfg.NATS.QueueGroup == "" {
		cfg.NATS.QueueGroup = "user-order-history-group"
	}

	return &cfg, nil
}
