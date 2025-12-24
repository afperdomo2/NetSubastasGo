package handlers

import (
	"afperdomo2/go/netsubastas/api/bidding"
	"afperdomo2/go/netsubastas/api/catalog"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuctionHandler struct {
	CatalogClient catalog.CatalogServiceClient
	BiddingClient bidding.BiddingServiceClient
}

// GetProducts maneja GET /products
func (h *AuctionHandler) GetProducts(c *gin.Context) {
	resp, err := h.CatalogClient.ListProducts(context.Background(), &catalog.ListProductsRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener el catálogo de productos"})
		return
	}
	c.JSON(http.StatusOK, resp.Products)
}

// PlaceBid maneja POST /bid
func (h *AuctionHandler) PlaceBid(c *gin.Context) {
	var req struct {
		ProductID string  `json:"product_id"`
		Amount    float64 `json:"amount"`
	}

	// 1. Validar la solicitud
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud inválida"})
		return
	}

	// 2. Llamar al servicio de pujas (gRPC)
	resp, err := h.BiddingClient.PlaceBid(context.Background(), &bidding.BidRequest{
		ProductId: req.ProductID,
		Amount:    req.Amount,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar la puja"})
		return
	}
	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}
	c.JSON(http.StatusOK, resp)
}
