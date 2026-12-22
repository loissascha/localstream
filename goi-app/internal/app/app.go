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

	menuSelected int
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

	a.drawTopMenu(ui)
}

func (a *App) drawTopMenu(ui *goi.UI) {
	prev := ui.Theme.Gap
	ui.Theme.Gap = 35
	u := ui.Split(goi.Flex(1), goi.Fixed(600), goi.Flex(1))
	ui.Theme.Gap = prev
	u[0].Label("Logo")
	u[1].Box(goi.BoxStyle{
		ContentWidth:    600,
		HorizontalAlign: goi.AlignCenter,
		VerticalAlign:   goi.AlignBottom,
	}, func(u *goi.UI) {
		u.Tabs("main_menu_tabs", []string{"Home", "Shows", "Movies", "Collections"}, &a.menuSelected)
	})
	u[2].Box(goi.BoxStyle{
		FitContent:      true,
		HorizontalAlign: goi.AlignRight,
		VerticalAlign:   goi.AlignTop,
	}, func(u *goi.UI) {
		u.Label("Profile")
	})
}
