package app

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type App struct {
	config  *config.Config
	lclient *localstream.Client
	serverSelection
	profileSelection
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

	// if no localstream client created yet -> create it
	if a.lclient == nil {
		a.lclient = localstream.NewClient(activeServer.Address)
	}

	// if no profile selected
	if a.selectedProfile == nil {
		a.drawServerProfileSelection(ui)
		return
	}
}

func (a *App) drawTopMenu(ui *goi.UI) {

}
