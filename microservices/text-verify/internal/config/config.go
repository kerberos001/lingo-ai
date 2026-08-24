package config

import (
	"os"
)

type Config struct {
	RabbitMQURL string
}

// LoadConfig reads configuration from system environment variables
func LoadConfig() *Config {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		// Fallback default value for local Mac terminal development
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}

	return &Config{
		RabbitMQURL: rabbitURL,
	}
}
