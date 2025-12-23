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
		CurrentPrice: product.CurrentPrice,
		IsActive:     product.IsActive,
	}, nil
}
