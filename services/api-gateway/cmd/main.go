package main

import (
	"afperdomo2/go/netsubastas/api/bidding"
	"afperdomo2/go/netsubastas/api/catalog"
	"afperdomo2/go/netsubastas/services/api-gateway/internal/handlers"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 1. Cargar variables de entorno
	if err := godotenv.Load("../.env"); err != nil {
		panic("[ERROR] ❌ Fallo al cargar el archivo .env: configuración requerida no disponible")
	}
	port := os.Getenv("PORT")
	catAddr := os.Getenv("CATALOG_SERVICE_ADDR")
	bidAddr := os.Getenv("BIDDING_SERVICE_ADDR")

	// 2. Conectar los servicios
	// 2.1. Conexión al Catalog Service
	catConn, _ := grpc.NewClient(catAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	catClient := catalog.NewCatalogServiceClient(catConn)

	// 2.2. Conexión al Bidding Service
	bidConn, _ := grpc.NewClient(bidAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	bidClient := bidding.NewBiddingServiceClient(bidConn)

	h := &handlers.AuctionHandler{
		CatalogClient: catClient,
		BiddingClient: bidClient,
	}

	r := gin.Default()

	// Rutas
	r.GET("/products", h.GetProducts)
	r.POST("/bid", h.PlaceBid)

	log.Printf("[INFO] 🚀 API Gateway iniciado en http://localhost:%s", port)
	r.Run(":" + port)
}
