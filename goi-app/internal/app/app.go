package app

import "github.com/loissascha/goi"

type App struct {
}

func NewApp() *App {
	return &App{}
}

func (a *App) Draw(ui *goi.UI) {
	ui.Label("Some Label")
}
