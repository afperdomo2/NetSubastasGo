package main

import (
	"afperdomo2/go/netsubastas/api/catalog"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/kafka"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/repository"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/server"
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
		panic("[ERROR] ❌ Fallo al cargar el archivo .env: configuración requerida no disponible")
	}

	// 2. Inicializar DB
	db := repository.InitDB()
	repository.SeedProducts(db) // Ejecutar Semillas (Agrega esta línea)

	// 3. Iniciar el Consumidor de kafka en segundo plano
	go kafka.StartConsumer(db)

	// 4. Crear el listener TCP (el puerto donde vivirá el servicio)
	port := os.Getenv("GRPC_PORT")
	list, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al crear listener TCP en puerto %s: %v", port, err)
	}

	// 5. Crear el servidor gRPC
	grpcServer := grpc.NewServer()

	// 6. Registrar nuestro servicio implementado
	catalog.RegisterCatalogServiceServer(grpcServer, &server.CatalogServer{DB: db})
	log.Printf("[INFO] 🚀 Servicio de Catálogo iniciado en puerto %s", port)
	reflection.Register(grpcServer)

	// 7. Iniciar el servidor gRPC
	if err := grpcServer.Serve(list); err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al iniciar servidor gRPC: %v", err)
	}
}
