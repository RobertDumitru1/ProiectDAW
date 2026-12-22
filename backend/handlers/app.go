package handlers

import "studyhub/config"

// App adună dependențele folosite de toate rutele HTTP.
type App struct {
	Config config.Config
}

// NewApp construiește instanța aplicației HTTP.
func NewApp(cfg config.Config) *App {
	return &App{
		Config: cfg,
	}
}
