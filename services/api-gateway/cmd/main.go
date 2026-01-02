package main

import (
	"afperdomo2/go/netsubastas/api/bidding"
	"afperdomo2/go/netsubastas/api/catalog"
	"afperdomo2/go/netsubastas/services/api-gateway/config"
	_ "afperdomo2/go/netsubastas/services/api-gateway/docs" // Importar docs generados
	"afperdomo2/go/netsubastas/services/api-gateway/internal/handlers"
	"afperdomo2/go/netsubastas/services/api-gateway/internal/redis"
	"afperdomo2/go/netsubastas/services/api-gateway/internal/ws"
	"log"

	"github.com/gin-gonic/gin"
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
	// 1. Cargar y validar configuración
	cfg := config.LoadConfig()

	// 2. Conectar los servicios
	// 2.1. Conexión al Catalog Service
	catConn, _ := grpc.NewClient(cfg.CatalogServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	catClient := catalog.NewCatalogServiceClient(catConn)

	// 2.2. Conexión al Bidding Service
	bidConn, _ := grpc.NewClient(cfg.BiddingServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	bidClient := bidding.NewBiddingServiceClient(bidConn)

	h := &handlers.AuctionHandler{
		CatalogClient: catClient,
		BiddingClient: bidClient,
	}

	// 3. Redis
	rdb, err := redis.InitRedis(cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al conectar con Redis: %v", err)
	}

	// 4. Crear y arrancar el Hub
	hub := ws.NewHub(rdb)
	go hub.ListenForUpdates() // Escuchar actualizaciones de Redis

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Rutas
	r.GET("/ws", func(c *gin.Context) {
		hub.HandleWS(c.Writer, c.Request)
	})

	r.GET("/api/products/:id/bids", h.GetProductHistory)
	r.GET("/api/products", h.GetProducts)
	r.PATCH("/api/products/:id/close", h.CloseAuction)
	r.PATCH("/api/products/:id/reopen", h.ReopenAuction)
	r.POST("/api/bid", h.PlaceBid)

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Printf("[INFO] 🚀 API Gateway iniciado en http://localhost:%s/api", cfg.Port)
	log.Printf("[INFO] 📱 Websocket en ws://localhost:%s/ws", cfg.Port)
	log.Printf("[INFO] 📖 Documentación Swagger en http://localhost:%s/swagger/index.html", cfg.Port)
	r.Run(":" + cfg.Port)
}
