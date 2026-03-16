package app

import "github.com/fedotovmax/smh-test/internal/config"

type App struct {
	config *config.Config
}

func NewApp(config *config.Config) *App {
	return &App{
		config: config,
	}
}

func (a *App) Run() error {

}
