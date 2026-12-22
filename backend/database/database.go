package database

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strings"

	_ "github.com/glebarez/go-sqlite"
)

//go:embed schema.sql
var schemaSQL string

// Open deschide baza de date SQLite cu foreign_keys activ și aplică schema tabelelor.
func Open(dbPath string) (*sql.DB, error) {
	dsn := buildDSN(dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("deschidere sqlite: %w", err)
	}

	// O singură conexiune evită blocările de scriere în SQLite și păstrează :memory: comun în teste.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		db.Close()
		return nil, fmt.Errorf("activare foreign_keys: %w", err)
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("aplicare schema.sql: %w", err)
	}

	return db, nil
}

func buildDSN(dbPath string) string {
	if strings.Contains(dbPath, "?") {
		return dbPath + "&_pragma=foreign_keys(1)"
	}
	return dbPath + "?_pragma=foreign_keys(1)"
}
