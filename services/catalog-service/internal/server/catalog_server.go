package server

import (
	"afperdomo2/go/netsubastas/api/catalog"
	"afperdomo2/go/netsubastas/services/catalog-service/internal/models"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// CatalogServer es la estructura que implementará la interfaz definida en el .proto
type CatalogServer struct {
	catalog.UnimplementedCatalogServiceServer
	DB *gorm.DB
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

// Implementación de ListProducts
func (s *CatalogServer) ListProducts(ctx context.Context, req *catalog.ListProductsRequest) (*catalog.ListProductsResponse, error) {
	var products []models.Product

	// Buscamos solo los productos activos
	if err := s.DB.Where("is_active = ?", true).Find(&products).Error; err != nil {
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
