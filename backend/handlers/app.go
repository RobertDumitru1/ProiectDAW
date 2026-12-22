package handlers

import (
	"studyhub/config"
	"studyhub/store"
)

type App struct {
	Config config.Config
	Store  *store.Store
}

func NewApp(cfg config.Config, st *store.Store) *App {
	return &App{
		Config: cfg,
		Store:  st,
	}
}
