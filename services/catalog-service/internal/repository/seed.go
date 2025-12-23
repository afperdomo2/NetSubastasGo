package repository

import (
	"afperdomo2/go/netsubastas/services/catalog-service/internal/models"
	"log"

	"gorm.io/gorm"
)

func SeedProducts(db *gorm.DB) {
	// 1. Verificamos si ya hay productos para no duplicar
	var count int64
	db.Model(&models.Product{}).Count(&count)
	if count > 0 {
		log.Println("La base de datos ya tiene datos, saltando el seeding...")
		return
	}

	// 2. Definimos productos de prueba
	products := []models.Product{
		{
			Name:         "iPhone 15 Pro",
			Description:  "Nuevo, sellado, color Titanio",
			InitialPrice: 999.00,
			CurrentPrice: 999.00,
			IsActive:     true,
		},
		{
			Name:         "MacBook Air M2",
			Description:  "8GB RAM, 256GB SSD",
			InitialPrice: 1200.00,
			CurrentPrice: 1200.00,
			IsActive:     true,
		},
		{
			Name:         "Reloj Antiguo",
			Description:  "Pieza de colección del siglo XIX",
			InitialPrice: 500.00,
			CurrentPrice: 500.00,
			IsActive:     false, // Producto inactivo para pruebas
		},
	}

	// 3. Insertar en la DB
	if err := db.Create(&products).Error; err != nil {
		log.Fatalf("Error al insertar semillas: %v", err)
	}

	log.Println("¡Semillas insertadas con éxito!")
}
