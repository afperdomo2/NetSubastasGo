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
		log.Println("[INFO] ℹ️ Base de datos ya contiene datos, omitiendo seeding")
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
		{
			Name:         "Cámara DSLR Canon",
			Description:  "Modelo EOS 5D Mark IV",
			InitialPrice: 1500.00,
			CurrentPrice: 1500.00,
			IsActive:     true,
		},
		{
			Name:         "Bicicleta de Montaña",
			Description:  "Cuadro de aluminio, 21 velocidades",
			InitialPrice: 300.00,
			CurrentPrice: 300.00,
			IsActive:     true,
		},
		{
			Name:         "Auriculares Bluetooth",
			Description:  "Cancelación de ruido activa",
			InitialPrice: 150.00,
			CurrentPrice: 150.00,
			IsActive:     true,
		},
		{
			Name:         "Smart TV 4K",
			Description:  "Pantalla de 55 pulgadas, HDR",
			InitialPrice: 700.00,
			CurrentPrice: 700.00,
			IsActive:     true,
		},
	}

	// 3. Insertar en la DB
	if err := db.Create(&products).Error; err != nil {
		log.Fatalf("[ERROR] ❌ Fallo al insertar datos de prueba: %v", err)
	}

	log.Println("[SUCCESS] ✅ Datos de prueba insertados exitosamente")
}
