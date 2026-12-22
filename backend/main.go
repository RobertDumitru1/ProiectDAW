package main

import (
	"log"

	"studyhub/config"
	"studyhub/handlers"
)

func main() {
	cfg := config.Load()
	app := handlers.NewApp(cfg)
	router := app.Router()

	log.Printf("Serverul StudyHub pornește pe http://localhost:%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("eroare la pornirea serverului: %v", err)
	}
}
