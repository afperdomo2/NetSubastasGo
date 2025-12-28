package main

import (
	"afperdomo2/go/netsubastas/api/bidding"
	"afperdomo2/go/netsubastas/api/catalog"
	_ "afperdomo2/go/netsubastas/services/api-gateway/docs" // Importar docs generados
	"afperdomo2/go/netsubastas/services/api-gateway/internal/handlers"
	"afperdomo2/go/netsubastas/services/api-gateway/internal/redis"
	"afperdomo2/go/netsubastas/services/api-gateway/internal/ws"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// @title           API Gateway NetSubastasGo
// @version         1.0
// @description     API Gateway para el sistema de subastas.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

func main() {
	// 1. Cargar variables de entorno
	if err := godotenv.Load(".env"); err != nil {
		if err := godotenv.Load("../.env"); err != nil {
			panic("[ERROR] ❌ Fallo al cargar el archivo .env: configuración requerida no disponible")
		}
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

	// 3. Redis
	rdb := redis.InitRedis()

	// 4. Crear y arrancar el Hub
	hub := ws.NewHub(rdb)
	go hub.ListenForUpdates() // Escuchar actualizaciones de Redis

	r := gin.Default()

	// Rutas
	r.GET("/ws", func(c *gin.Context) {
		hub.HandleWS(c.Writer, c.Request)
	})

	r.GET("/api/products/:id/bids", h.GetProductHistory)
	r.GET("/api/products", h.GetProducts)
	r.POST("/api/bid", h.PlaceBid)

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Printf("[INFO] 🚀 API Gateway iniciado en http://localhost:%s/api", port)
	log.Printf("[INFO] 📱 Websocket en ws://localhost:%s/ws", port)
	log.Printf("[INFO] 📖 Documentación Swagger en http://localhost:%s/swagger/index.html", port)
	r.Run(":" + port)
}
