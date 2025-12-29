package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBPort        string
	GRPCPort      string
	RedisAddr     string
	RedisPassword string
	KafkaBrokers  string
}

func LoadConfig() *Config {
	// Cargar variables de entorno desde archivos .env
	_ = godotenv.Load()          // Busca en ./
	_ = godotenv.Load("../.env") // Busca en ../

	cfg := &Config{
		DBHost:        getEnv("DB_HOST"),
		DBUser:        getEnv("DB_USER"),
		DBPassword:    getEnv("DB_PASSWORD"),
		DBName:        getEnv("DB_NAME"),
		DBPort:        getEnv("DB_PORT"),
		GRPCPort:      getEnv("GRPC_PORT"),
		RedisAddr:     getEnv("REDIS_ADDR"),
		RedisPassword: getEnv("REDIS_PASSWORD"),
		KafkaBrokers:  getEnv("KAFKA_BROKERS"),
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
