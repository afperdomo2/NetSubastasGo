package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	CatalogServiceAddr string
	BiddingServiceAddr string
	RedisAddr          string
	RedisPassword      string
}

func LoadConfig() *Config {
	// Cargar variables de entorno desde archivos .env
	_ = godotenv.Load()          // Busca en ./
	_ = godotenv.Load("../.env") // Busca en ../

	cfg := &Config{
		Port:               getEnv("PORT"),
		CatalogServiceAddr: getEnv("CATALOG_SERVICE_ADDR"),
		BiddingServiceAddr: getEnv("BIDDING_SERVICE_ADDR"),
		RedisAddr:          getEnv("REDIS_ADDR"),
		RedisPassword:      getEnv("REDIS_PASSWORD"),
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
