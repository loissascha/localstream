package app

import (
	"context"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/config"
)

type App struct {
	config *config.Config
	serverSelection
}

func NewApp(c *config.Config) *App {
	return &App{
		config: c,
	}
}

func (a *App) Draw(ui *goi.UI) {
	activeServer := a.config.ActiveServer()

	// draw server selection
	if activeServer == nil {
		a.drawServerSelection(ui)
		return
	}

	ui.Label("Server is not nil")
	if ui.Button("change_server", "Change Server") {
		a.config.SetActiveServer(context.Background(), uuid.Nil())
	}

}
