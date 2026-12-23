package main

import (
	"log"

	"studyhub/config"
	"studyhub/database"
	"studyhub/handlers"
	"studyhub/repository"
	"studyhub/services"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("eroare la deschiderea bazei de date: %v", err)
	}
	defer database.Close(db)

	repo := repository.New(db)
	svc := services.New(repo, cfg.UploadDir, cfg.SessionDuration)

	if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
		if err := svc.EnsureAdmin(cfg.AdminEmail, cfg.AdminPassword); err != nil {
			log.Fatalf("eroare la crearea contului de administrator: %v", err)
		}
		log.Printf("Contul de administrator (%s) este pregatit.", cfg.AdminEmail)
	}

	app := handlers.NewApp(cfg, svc)
	router := app.Router()

	log.Printf("Serverul StudyHub porneste pe http://localhost:%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("eroare la pornirea serverului: %v", err)
	}
}
