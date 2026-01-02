package server

import (
	"afperdomo2/go/netsubastas/api/catalog"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// CatalogServer es la estructura que implementará la interfaz definida en el .proto
type CatalogServer struct {
	catalog.UnimplementedCatalogServiceServer
	DB    *gorm.DB
	Redis *redis.Client
}

// GetProduct busca un producto en la DB y lo devuelve en formato gRPC
func (s *CatalogServer) GetProduct(ctx context.Context, req *catalog.GetProductRequest) (*catalog.ProductResponse, error) {
	var product models.Product

	// Buscamos por ID (ID en GORM suele ser uint, req.ProductId es string)
	if err := s.DB.First(&product, req.GetProductId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("producto no encontrado")
		}
		return nil, err
	}

	// Transformamos el modelo de DB al mensaje de respuesta gRPC
	return &catalog.ProductResponse{
		Id:           fmt.Sprintf("%d", product.ID), // Convertimos uint a string
		Name:         product.Name,
		Description:  product.Description,
		CurrentPrice: product.CurrentPrice,
		IsActive:     product.IsActive,
		LastBidder:   product.LastBidder,
	}, nil
}

// CloseAuction cierra la subasta de un producto: marca como inactivo y retorna ganador y precio final.
func (s *CatalogServer) CloseAuction(ctx context.Context, req *catalog.CloseAuctionRequest) (*catalog.CloseAuctionResponse, error) {
	var product models.Product

	// Buscar el producto
	if err := s.DB.First(&product, req.GetProductId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &catalog.CloseAuctionResponse{Success: false}, errors.New("producto no encontrado")
		}
		return &catalog.CloseAuctionResponse{Success: false}, err
	}

	// Si ya está inactivo, devolver el estado actual
	if !product.IsActive {
		return &catalog.CloseAuctionResponse{
			Success:    true,
			WinnerName: product.LastBidder,
			FinalPrice: product.CurrentPrice,
		}, nil
	}

	// Actualizar en transacción: marcar inactivo
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Product{}).Where("id = ?", req.GetProductId()).Update("is_active", false).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return &catalog.CloseAuctionResponse{Success: false}, err
	}

	// Publicar evento de cierre en Redis para notificar a clientes WebSocket
	if s.Redis != nil {
		payload := map[string]any{
			"event":       "auction_closed",
			"product_id":  req.GetProductId(),
			"winner_name": product.LastBidder,
			"final_price": product.CurrentPrice,
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
		}
		if b, err := json.Marshal(payload); err == nil {
			s.Redis.Publish(context.Background(), "auction_updates", b)
		}
	}

	return &catalog.CloseAuctionResponse{
		Success:    true,
		WinnerName: product.LastBidder,
		FinalPrice: product.CurrentPrice,
	}, nil
}

// ReopenAuction reabre la subasta de un producto: marca como activo.
func (s *CatalogServer) ReopenAuction(ctx context.Context, req *catalog.CloseAuctionRequest) (*catalog.CloseAuctionResponse, error) {
	var product models.Product

	// Buscar el producto
	if err := s.DB.First(&product, req.GetProductId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &catalog.CloseAuctionResponse{Success: false}, errors.New("producto no encontrado")
		}
		return &catalog.CloseAuctionResponse{Success: false}, err
	}

	// Si ya está activo, devolver éxito
	if product.IsActive {
		return &catalog.CloseAuctionResponse{
			Success:    true,
			WinnerName: product.LastBidder,
			FinalPrice: product.CurrentPrice,
		}, nil
	}

	// Actualizar en transacción: marcar activo
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Product{}).Where("id = ?", req.GetProductId()).Update("is_active", true).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return &catalog.CloseAuctionResponse{Success: false}, err
	}

	// Publicar evento de reapertura en Redis
	if s.Redis != nil {
		payload := map[string]any{
			"event":         "auction_reopened",
			"product_id":    req.GetProductId(),
			"current_price": product.CurrentPrice,
			"timestamp":     time.Now().UTC().Format(time.RFC3339),
		}
		if b, err := json.Marshal(payload); err == nil {
			s.Redis.Publish(context.Background(), "auction_updates", b)
		}
	}

	return &catalog.CloseAuctionResponse{
		Success:    true,
		WinnerName: product.LastBidder,
		FinalPrice: product.CurrentPrice,
	}, nil
}

// Implementación de ListProducts
func (s *CatalogServer) ListProducts(ctx context.Context, req *catalog.ListProductsRequest) (*catalog.ListProductsResponse, error) {
	var products []models.Product

	// Buscamos solo los productos activos
	if err := s.DB.Find(&products).Error; err != nil {
		return nil, err
	}

	// Convertimos los modelos de GORM (DB) al formato de gRPC
	var grpcProducts []*catalog.ProductResponse
	for _, product := range products {
		grpcProducts = append(grpcProducts, &catalog.ProductResponse{
			Id:           fmt.Sprintf("%d", product.ID),
			Name:         product.Name,
			Description:  product.Description,
			CurrentPrice: product.CurrentPrice,
			IsActive:     product.IsActive,
			LastBidder:   product.LastBidder,
		})
	}

	return &catalog.ListProductsResponse{
		Products: grpcProducts,
	}, nil
}

// GetProductHistory obtiene el historial de pujas de un producto específico
func (s *CatalogServer) GetProductHistory(ctx context.Context, req *catalog.GetProductHistoryRequest) (*catalog.GetProductHistoryResponse, error) {
	var history []models.BidHistory

	// Buscamos las pujas del producto, ordenadas de la más reciente a la más antigua
	err := s.DB.Where("product_id = ?", req.ProductId).Order("created_at desc").Find(&history).Error
	if err != nil {
		return nil, err
	}

	var grpcBids []*catalog.BidHistoryResponse
	for _, bid := range history {
		grpcBids = append(grpcBids, &catalog.BidHistoryResponse{
			UserId:    bid.UserID,
			UserName:  bid.UserName,
			Amount:    bid.Amount,
			CreatedAt: bid.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &catalog.GetProductHistoryResponse{
		Bids: grpcBids,
	}, nil
}
