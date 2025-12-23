package kafka

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"

	"github.com/segmentio/kafka-go"
)

type BidEvent struct {
	ProductID string  `json:"product_id"`
	Amount    float64 `json:"amount"`
}

type KafkaProducer struct {
	Writer *kafka.Writer
}

// InitProducer inicializa y devuelve un productor de Kafka
func InitProducer() *KafkaProducer {
	brokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")

	writer := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  "bid-events",
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true,
	}

	return &KafkaProducer{Writer: writer}
}

// PublishBid publica un evento de oferta en Kafka
func (p *KafkaProducer) PublishBid(ctx context.Context, productID string, amount float64) error {
	event := BidEvent{
		ProductID: productID,
		Amount:    amount,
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
		log.Printf("❌ Error publicando en Kafka: %v", err)
	}
	return err
}
