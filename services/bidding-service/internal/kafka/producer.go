package kafka

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

type BidEvent struct {
	ProductID string  `json:"product_id"`
	Amount    float64 `json:"amount"`
	UserID    string  `json:"user_id"`
	UserName  string  `json:"user_name"`
}

type KafkaProducer struct {
	Writer *kafka.Writer
}

// InitProducer inicializa y devuelve un productor de Kafka
func InitProducer(brokers string) *KafkaProducer {
	brokersList := strings.Split(brokers, ",")
	topic := "bid-events"

	// Crear el topic manualmente al inicio
	conn, err := kafka.Dial("tcp", brokersList[0])
	if err == nil {
		defer conn.Close()

		topicConfig := kafka.TopicConfig{
			Topic:             topic,
			NumPartitions:     1,
			ReplicationFactor: 1,
		}
		err = conn.CreateTopics(topicConfig)
		if err != nil {
			log.Printf("[WARN] ⚠️ Fallo al crear topic en Kafka (posiblemente ya existe): %v", err)
		}
	}

	log.Println("[INFO] 📨 Productor Kafka iniciado correctamente")

	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokersList...),
		Topic:        topic,
		Balancer:     &kafka.Hash{},    // Balanceo basado en la clave (ProductID)
		MaxAttempts:  10,               // Más intentos para superar parpadeos de red
		RequiredAcks: kafka.RequireAll, // Garantiza que todos los brokers recibieron la puja

		// Optimización de confiabilidad
		WriteTimeout: 10 * time.Second, // Tiempo de espera para escribir mensajes
		ReadTimeout:  10 * time.Second, // Tiempo de espera para leer respuestas

		AllowAutoTopicCreation: false, // En producción, mejor que el tópico esté pre-creado
	}

	return &KafkaProducer{Writer: writer}
}

// PublishBid publica un evento de oferta en Kafka
func (p *KafkaProducer) PublishBid(ctx context.Context, productID string, amount float64, userID string, userName string) error {
	event := BidEvent{
		ProductID: productID,
		Amount:    amount,
		UserID:    userID,
		UserName:  userName,
	}

	messageBytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = p.Writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(productID),
		Value: messageBytes,
	})
	if err != nil {
		log.Printf("[ERROR] ❌ Fallo al publicar mensaje en Kafka: %v", err)
	}
	return err
}
