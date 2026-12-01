package main

import (
	"log"

	"projects-api/config"
	"projects-api/database"
	"projects-api/internal/routes"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("erro ao conectar no MySQL: %v", err)
	}
	defer db.Close()

	router := routes.Setup(db)

	log.Printf("API rodando na porta %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
