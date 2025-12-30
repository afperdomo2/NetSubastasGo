package main

import (
	"afperdomo2/go/netsubastas/api/catalog"
	"afperdomo2/go/netsubastas/services/catalog-service/config"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/kafka"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/redis"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/repository"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/server"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 1. Cargar y validar configuración
	cfg := config.LoadConfig()

	// 2. Inicializar DB
	db := repository.InitDB(cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)
	repository.SeedProducts(db) // Ejecutar Semillas

	// 3. Redis
	rdb, err := redis.InitRedis(cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al conectar con Redis: %v", err)
	}

	// 4. Iniciar el Consumidor de kafka en segundo plano
	go kafka.StartConsumer(db, rdb, cfg.KafkaBrokers)

	// 5. Crear el listener TCP (el puerto donde vivirá el servicio)
	list, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al crear listener TCP en puerto %s: %v", cfg.GRPCPort, err)
	}

	// 6. Crear el servidor gRPC
	grpcServer := grpc.NewServer()

	// 7. Registrar nuestro servicio implementado
	catalog.RegisterCatalogServiceServer(grpcServer, &server.CatalogServer{DB: db, Redis: rdb})
	log.Printf("[INFO] 🚀 Servicio de Catálogo iniciado en puerto %s", cfg.GRPCPort)
	reflection.Register(grpcServer)

	// 8. Iniciar el servidor gRPC
	if err := grpcServer.Serve(list); err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al iniciar servidor gRPC: %v", err)
	}
}
