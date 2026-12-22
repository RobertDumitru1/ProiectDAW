package main

import (
	"log"

	"studyhub/config"
	"studyhub/database"
	"studyhub/handlers"
	"studyhub/store"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("eroare la deschiderea bazei de date: %v", err)
	}
	defer db.Close()

	st := store.New(db)
	app := handlers.NewApp(cfg, st)
	router := app.Router()

	log.Printf("Serverul StudyHub pornește pe http://localhost:%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("eroare la pornirea serverului: %v", err)
	}
}
