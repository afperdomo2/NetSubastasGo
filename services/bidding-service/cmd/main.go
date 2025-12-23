package main

import (
	"afperdomo2/go/netsubastas/api/bidding"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/client"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/kafka"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/redis"
	"afperdomo2/go/netsubastas/services/bidding-service/internal/server"
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 1. Cargar variables de entorno
	if err := godotenv.Load("../.env"); err != nil {
		panic("❌ Error al cargar el archivo .env")
	}

	// Imprimir una variable de entorno, por ejemplo, el puerto gRPC
	log.Printf("KAFKA_BROKERS: %s", os.Getenv("KAFKA_BROKERS"))

	// 2. Redis
	rdb := redis.InitRedis()

	// 3. Cliente de Catalog Service
	catClient := client.NewCatalogClient(os.Getenv("CATALOG_SERVICE_ADDR"))

	// 4. Inicializar Kafka Producer
	kProducer := kafka.InitProducer()
	defer kProducer.Writer.Close() // Cerrar el escritor de Kafka al finalizar

	// 4. Crear el listener TCP (el puerto donde vivirá el servicio)
	port := os.Getenv("GRPC_PORT")
	list, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("❌ Error al crear el listener en el puerto %s: %v", port, err)
	}

	// 5. Crear el servidor gRPC
	grpcServer := grpc.NewServer()

	// 6. Registrar nuestro servicio implementado
	bidding.RegisterBiddingServiceServer(grpcServer, &server.BiddingServer{
		RedisClient:   rdb,
		CatalogClient: catClient,
		KafkaProducer: kProducer,
	})
	log.Printf("✅ Bidding Service corriendo en el puerto %s...", port)
	reflection.Register(grpcServer)

	// 7. Iniciar el servidor gRPC
	if err := grpcServer.Serve(list); err != nil {
		log.Fatalf("❌ Error al iniciar el servidor gRPC: %v", err)
	}
}
