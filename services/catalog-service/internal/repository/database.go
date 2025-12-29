package repository

import (
	"afperdomo2/go/netsubastas/services/catalog-service/internal/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(host, user, password, dbname, port string) *gorm.DB {
	// Construir la cadena de conexión utilizando los parámetros proporcionados
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host,
		user,
		password,
		dbname,
		port,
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
