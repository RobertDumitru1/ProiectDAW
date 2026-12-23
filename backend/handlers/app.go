package handlers

import (
	"studyhub/config"
	"studyhub/services"
)

type App struct {
	Config   config.Config
	Services *services.Services
}

func NewApp(cfg config.Config, svc *services.Services) *App {
	return &App{
		Config:   cfg,
		Services: svc,
	}
}
