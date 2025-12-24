package client

import (
	"afperdomo2/go/netsubastas/api/catalog"
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type CatalogClient struct {
	service catalog.CatalogServiceClient
}

// NewCatalogClient crea un nuevo cliente gRPC para el servicio de catálogo
func NewCatalogClient(addr string) *CatalogClient {
	// Establecemos conexión con el servicio de catálogo
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic("[ERROR] ❌ Fallo al conectar con el Servicio de Catálogo: " + err.Error())
	}

	return &CatalogClient{
		service: catalog.NewCatalogServiceClient(conn),
	}
}

// CheckProduct verifica la existencia de un producto por su ID
func (c *CatalogClient) CheckProduct(id string) (*catalog.ProductResponse, error) {
	return c.service.GetProduct(context.Background(), &catalog.GetProductRequest{
		ProductId: id,
	})
}
