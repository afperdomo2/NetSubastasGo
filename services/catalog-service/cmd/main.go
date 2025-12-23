package main

import (
	"afperdomo2/go/netsubastas/api/catalog"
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
	godotenv.Load()
	if err := godotenv.Load(); err != nil {
		panic("❌ Error al cargar el archivo .env")
	}

	// 1. Inicializar DB
	db := repository.InitDB()
	repository.SeedProducts(db) // Ejecutar Semillas (Agrega esta línea)

	// 2. Crear el listener TCP (el puerto donde vivirá el servicio)
	port := os.Getenv("GRPC_PORT")
	list, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("❌ Error al crear el listener en el puerto %s: %v", port, err)
	}

	// 3. Crear el servidor gRPC
	grpcServer := grpc.NewServer()

	// 4. Registrar nuestro servicio implementado
	catalog.RegisterCatalogServiceServer(grpcServer, &server.CatalogServer{DB: db})
	log.Printf("✅ Catalog Service corriendo en el puerto %s...", port)
	reflection.Register(grpcServer)

	// 5. Iniciar el servidor gRPC
	if err := grpcServer.Serve(list); err != nil {
		log.Fatalf("❌ Error al iniciar el servidor gRPC: %v", err)
	}
}
