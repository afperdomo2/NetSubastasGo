package server

import (
	"afperdomo2/go/netsubastas/api/bidding"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/client"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/kafka"
	"context"
	"errors"
	"fmt"

	bidRedis "afperdomo2/go/netsubastas/services/bidding-service/internal/redis"

	"github.com/redis/go-redis/v9"
)

type BiddingServer struct {
	bidding.UnimplementedBiddingServiceServer
	RedisClient   *redis.Client
	CatalogClient *client.CatalogClient
	KafkaProducer *kafka.KafkaProducer
}

func (s *BiddingServer) PlaceBid(ctx context.Context, req *bidding.BidRequest) (*bidding.BidResponse, error) {
	// 1. Validar con Catalog Service (gRPC)
	product, err := s.CatalogClient.CheckProduct(req.GetProductId())
	if err != nil {
		return nil, errors.New("El producto no existe o el servicio de catálogo no está disponible")
	}

	if !product.IsActive {
		return nil, errors.New("No se pueden realizar pujas en un producto inactivo")
	}

	// 2. Validar y guardar la puja en Redis
	success, err := bidRedis.SetHighestBid(ctx, s.RedisClient, req.GetProductId(), req.GetAmount())
	if err != nil {
		return nil, fmt.Errorf("error interno al procesar la puja: %v", err)
	}

	if !success {
		return &bidding.BidResponse{
			Success:       false,
			Message:       "La puja debe ser mayor al precio actual",
			NewHighestBid: 0, // TODO: Obtener el valor actual de Redis para retornarlo aquí
		}, nil
	}

	// 3. Publicar evento en Kafka
	go func() {
		err := s.KafkaProducer.PublishBid(
			context.Background(),
			req.GetProductId(),
			req.GetAmount(),
			req.GetUserId(),
			req.GetUserName(),
		)
		if err != nil {
			fmt.Printf("[ERROR] ❌ Fallo al publicar puja en Kafka: %v\n", err)
		} else {
			fmt.Printf("[SUCCESS] ✅ Puja publicada exitosamente en Kafka para producto %s: %.2f\n", req.GetProductId(), req.GetAmount())
		}
	}()

	return &bidding.BidResponse{
		Success:       true,
		Message:       "Puja aceptada",
		NewHighestBid: req.GetAmount(),
	}, nil
}
