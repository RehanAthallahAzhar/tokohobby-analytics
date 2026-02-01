package config

import (
	"os"
	"strings"
)

type Config struct {
	Env           string
	LogLevel      string
	MigrationPath string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBSSLMode     string
	KafkaBrokers  []string
}

func LoadConfig() *Config {
	kafkaBrokersStr := getEnv("KAFKA_BROKERS", "localhost:9092")
	kafkaBrokers := strings.Split(kafkaBrokersStr, ",")

	return &Config{
		Env:           getEnv("ENV", "development"),
		LogLevel:      getEnv("LOG_LEVEL", "info"),
		MigrationPath: getEnv("MIGRATION_PATH", "file://db/migrations"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "user"),
		DBPassword:    getEnv("DB_PASSWORD", "supersecret123"),
		DBName:        getEnv("DB_NAME", "analytics"),
		DBSSLMode:     getEnv("DB_SSL_MODE", "disable"),
		KafkaBrokers:  kafkaBrokers,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
