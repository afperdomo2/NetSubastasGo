package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GRPCPort           string
	CatalogServiceAddr string
	RedisAddr          string
	RedisPassword      string
	KafkaBrokers       string
}

func LoadConfig() *Config {
	// Cargar variables de entorno desde archivos .env
	_ = godotenv.Load()          // Busca en ./
	_ = godotenv.Load("../.env") // Busca en ../

	cfg := &Config{
		GRPCPort:           getEnv("GRPC_PORT"),
		CatalogServiceAddr: getEnv("CATALOG_SERVICE_ADDR"),
		RedisAddr:          getEnv("REDIS_ADDR"),
		RedisPassword:      getEnv("REDIS_PASSWORD"),
		KafkaBrokers:       getEnv("KAFKA_BROKERS"),
	}

	return cfg
}

func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("[ERROR] ❌ La variable de entorno '%s' es obligatoria pero no está definida", key)
	}
	return value
}
