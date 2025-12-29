package main

import (
	"afperdomo2/go/netsubastas/api/bidding"
	"afperdomo2/go/netsubastas/services/bidding-service/config"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/client"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/kafka"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/redis"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/server"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 1. Cargar y validar configuración
	cfg := config.LoadConfig()

	// 2. Redis
	rdb, err := redis.InitRedis(cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al conectar con Redis: %v", err)
	}

	// 3. Cliente de Catalog Service
	catClient := client.NewCatalogClient(cfg.CatalogServiceAddr)

	// 4. Inicializar Kafka Producer
	kProducer := kafka.InitProducer(cfg.KafkaBrokers)
	defer kProducer.Writer.Close() // Cerrar el escritor de Kafka al finalizar

	// 5. Crear el listener TCP (el puerto donde vivirá el servicio)
	list, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al crear listener TCP en puerto %s: %v", cfg.GRPCPort, err)
	}

	// 6. Crear el servidor gRPC
	grpcServer := grpc.NewServer()

	// 7. Registrar nuestro servicio implementado
	bidding.RegisterBiddingServiceServer(grpcServer, &server.BiddingServer{
		RedisClient:   rdb,
		CatalogClient: catClient,
		KafkaProducer: kProducer,
	})
	log.Printf("[INFO] 🚀 Servicio de Pujas iniciado en puerto %s", cfg.GRPCPort)
	reflection.Register(grpcServer)

	// 8. Iniciar el servidor gRPC
	if err := grpcServer.Serve(list); err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al iniciar servidor gRPC: %v", err)
	}
}
