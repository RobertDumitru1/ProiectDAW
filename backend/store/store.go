package store

import "database/sql"

// Store încapsulează accesul la baza de date SQLite (doar interogări SQL, nimic despre HTTP).
type Store struct {
	DB *sql.DB
}

// New creează un Store peste conexiunea SQLite deschisă.
func New(db *sql.DB) *Store {
	return &Store{DB: db}
}
