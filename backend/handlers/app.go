package handlers

import (
	"studyhub/config"
	"studyhub/store"
)

// App adună dependențele folosite de toate rutele HTTP.
type App struct {
	Config config.Config
	Store  *store.Store
}

// NewApp construiește instanța aplicației HTTP.
func NewApp(cfg config.Config, st *store.Store) *App {
	return &App{
		Config: cfg,
		Store:  st,
	}
}
