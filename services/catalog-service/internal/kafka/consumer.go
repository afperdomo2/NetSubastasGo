package kafka

import (
	"afperdomo2/go/netsubastas/services/catalog-service/internal/models"
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
)

type BidEvent struct {
	ProductID string  `json:"product_id"`
	Amount    float64 `json:"amount"`
	UserID    string  `json:"user_id"`
	UserName  string  `json:"user_name"`
}

func StartConsumer(db *gorm.DB, rdb *redis.Client) {
	brokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")
	topic := "bid-events"

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  "catalog-group", // Importante para que Kafka gestione el offset
		MinBytes: 10e3,            // 10KB
		MaxBytes: 10e6,            // 10MB
	})

	log.Println("[INFO] 📨 Consumidor Kafka iniciado correctamente")

	for {
		// El Reader bloquea la ejecución hasta que llega un mensaje
		m, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("[ERROR] ❌ Fallo al leer mensaje de Kafka: %v", err)
			break
		}

		var event BidEvent
		if err := json.Unmarshal(m.Value, &event); err != nil {
			log.Printf("[ERROR] ❌ Fallo al deserializar mensaje de Kafka: %v", err)
			continue
		}

		// 1. Actualizar el producto en la base de datos
		log.Printf("[INFO] 📨 Actualizando precio del producto %s a %.2f en la DB", event.ProductID, event.Amount)
		err = db.Transaction(func(tx *gorm.DB) error {
			// 1.1. Actualizar el producto
			if err := tx.Model(&models.Product{}).Where("id = ?", event.ProductID).
				Updates(map[string]any{
					"current_price": event.Amount,
					"last_bidder":   event.UserName},
				).
				Error; err != nil {
				return err
			}
			// 1.2. Crear registro en el historial de subastas
			history := models.BidHistory{
				ProductID: event.ProductID,
				UserID:    event.UserID,
				UserName:  event.UserName,
				Amount:    event.Amount,
			}
			return tx.Create(&history).Error
		})
		if err != nil {
			log.Printf("❌ [kafka] Error actualizando el producto en la base de datos: %v", err)
		}

		// 2. Publicar la actualización en Redis Pub/Sub
		payload, _ := json.Marshal(event)
		rdb.Publish(context.Background(), "auction_updates", payload)
		log.Printf("[INFO] 📨 Publicada actualización en Redis para el producto %s", event.ProductID)
	}
}
