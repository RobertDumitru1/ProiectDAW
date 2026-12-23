package main

import (
	"errors"
	"log"

	"studyhub/config"
	"studyhub/database"
	"studyhub/seed"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("eroare la deschiderea bazei de date: %v", err)
	}
	defer database.Close(db)

	err = seed.Run(db, cfg.UploadDir)
	if errors.Is(err, seed.ErrAlreadySeeded) {
		log.Print("Datele demo exista deja, nu am schimbat nimic.")
		return
	}
	if err != nil {
		log.Printf("eroare la adaugarea datelor demo: %v", err)
		return
	}
	log.Printf("Datele demo au fost adaugate. Parola tuturor conturilor demo: %s", seed.Password)
}
