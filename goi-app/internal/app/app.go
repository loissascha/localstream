package app

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/config"
)

type App struct {
	config *config.Config
}

func NewApp(c *config.Config) *App {
	return &App{
		config: c,
	}
}

func (a *App) Draw(ui *goi.UI) {
	ui.Label("Some Label")
}
