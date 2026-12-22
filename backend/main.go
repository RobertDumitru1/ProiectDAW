package main

import (
	"log"

	"golang.org/x/crypto/bcrypt"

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

	if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("eroare la criptarea parolei de administrator: %v", err)
		}
		if err := st.EnsureAdmin(cfg.AdminEmail, string(hash)); err != nil {
			log.Fatalf("eroare la crearea contului de administrator: %v", err)
		}
		log.Printf("Contul de administrator (%s) este pregătit.", cfg.AdminEmail)
	}

	app := handlers.NewApp(cfg, st)
	router := app.Router()

	log.Printf("Serverul StudyHub pornește pe http://localhost:%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("eroare la pornirea serverului: %v", err)
	}
}
