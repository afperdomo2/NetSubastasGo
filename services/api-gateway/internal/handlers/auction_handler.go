package handlers

import (
	"afperdomo2/go/netsubastas/api/bidding"
	"afperdomo2/go/netsubastas/api/catalog"
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type ProductJSON struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	CurrentPrice float64 `json:"current_price"`
	IsActive     bool    `json:"is_active"`
	LastBidder   string  `json:"last_bidder"`
}

type AuctionHandler struct {
	CatalogClient catalog.CatalogServiceClient
	BiddingClient bidding.BiddingServiceClient
}

// cleanGRPCError extrae el mensaje de error limpio del error de gRPC
func cleanGRPCError(err error) string {
	if err == nil {
		return ""
	}
	errStr := err.Error()
	// Buscar "desc = " y extraer lo que viene después
	if idx := strings.Index(errStr, "desc = "); idx != -1 {
		msg := errStr[idx+7:] // 7 es la longitud de "desc = "
		// Capitalizar la primera letra
		if len(msg) > 0 {
			msg = strings.ToUpper(msg[:1]) + msg[1:]
		}
		return msg
	}
	return errStr
}

// GetProducts godoc
// @Summary      Listar productos
// @Description  Obtiene la lista de productos disponibles en el catálogo
// @Tags         products
// @Accept       json
// @Produce      json
// @Success      200  {object}  []catalog.ProductResponse
// @Failure      500  {object}  map[string]string
// @Router       /api/products [get]
func (h *AuctionHandler) GetProducts(c *gin.Context) {
	resp, err := h.CatalogClient.ListProducts(context.Background(), &catalog.ListProductsRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener el catálogo de productos"})
		return
	}
	products := make([]ProductJSON, len(resp.Products))
	for i, p := range resp.Products {
		products[i] = ProductJSON{
			ID:           p.Id,
			Name:         p.Name,
			Description:  p.Description,
			CurrentPrice: p.CurrentPrice,
			IsActive:     p.IsActive,
			LastBidder:   p.LastBidder,
		}
	}
	c.JSON(http.StatusOK, products)
}

type BidRequest struct {
	ProductID string  `json:"product_id" binding:"required"`
	Amount    float64 `json:"amount" binding:"required"`
	UserID    string  `json:"user_id" binding:"required"`
	UserName  string  `json:"user_name" binding:"required"`
}

// PlaceBid godoc
// @Summary      Realizar una puja
// @Description  Envía una puja para un producto específico
// @Tags         bidding
// @Accept       json
// @Produce      json
// @Param        bid  body      BidRequest  true  "Información de la puja"
// @Success      200  {object}  bidding.BidResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/bid [post]
func (h *AuctionHandler) PlaceBid(c *gin.Context) {
	var req BidRequest

	// 1. Validar la solicitud
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud inválida"})
		return
	}

	// 2. Llamar al servicio de pujas (gRPC)
	resp, err := h.BiddingClient.PlaceBid(context.Background(), &bidding.BidRequest{
		ProductId: req.ProductID,
		Amount:    req.Amount,
		UserId:    req.UserID,
		UserName:  req.UserName,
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

// GetProductHistory godoc
// @Summary      Obtener historial de pujas
// @Description  Obtiene el historial de pujas para un producto específico
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID del producto"
// @Success      200  {object}  catalog.GetProductHistoryResponse
// @Failure      500  {object}  map[string]string
// @Router       /api/products/{id}/bids [get]
func (h *AuctionHandler) GetProductHistory(c *gin.Context) {
	productID := c.Param("id")

	resp, err := h.CatalogClient.GetProductHistory(context.Background(), &catalog.GetProductHistoryRequest{
		ProductId: productID,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener el historial de pujas"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// CloseAuction godoc
// @Summary      Cerrar subasta
// @Description  Cierra la subasta de un producto (no se podrán enviar más pujas)
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID del producto"
// @Success      200  {object}  catalog.CloseAuctionResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/products/{id}/close [patch]
func (h *AuctionHandler) CloseAuction(c *gin.Context) {
	productID := c.Param("id")

	resp, err := h.CatalogClient.CloseAuction(context.Background(), &catalog.CloseAuctionRequest{ProductId: productID})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": cleanGRPCError(err)})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se pudo cerrar la subasta"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ReopenAuction godoc
// @Summary      Reabrir subasta
// @Description  Reabre la subasta de un producto (se podrán enviar nuevas pujas)
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID del producto"
// @Success      200  {object}  catalog.CloseAuctionResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/products/{id}/reopen [patch]
func (h *AuctionHandler) ReopenAuction(c *gin.Context) {
	productID := c.Param("id")

	resp, err := h.CatalogClient.ReopenAuction(context.Background(), &catalog.CloseAuctionRequest{ProductId: productID})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": cleanGRPCError(err)})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se pudo reabrir la subasta"})
		return
	}

	c.JSON(http.StatusOK, resp)
}
