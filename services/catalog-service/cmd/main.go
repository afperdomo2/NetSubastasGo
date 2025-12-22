package main

import (
	"afperdomo2/go/netsubastas/services/catalog-service/internal/repository"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// Cargar las variables de entorno desde el archivo .env
	if err := godotenv.Load(); err != nil {
		panic("❌ Error al cargar el archivo .env")
	}

	// Inicializar DB
	db := repository.InitDB()
	log.Println("✅ Conexión a la base de datos exitosa")
	_ = db
}
