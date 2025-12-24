package repository

import (
	"afperdomo2/go/netsubastas/services/catalog-service/internal/models"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	// Construir la cadena de conexión utilizando las variables de entorno
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	// Conectar a la base de datos
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("[ERROR] ❌ Fallo al conectar con la base de datos:", err)
	}

	// Migrar el esquema de la base de datos
	db.AutoMigrate(&models.Product{}, &models.BidHistory{})

	return db
}
