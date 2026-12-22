package app

import (
	"context"
	"fmt"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/assets"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type page int

const (
	PageServerSelection  page = 0
	PageProfileSelection page = 5
	PageMainArea         page = 10
	PageShowDetails      page = 20
)

type App struct {
	config  *config.Config
	lclient *localstream.Localstream
	serverSelection
	profileSelection

	page page

	lastMenuSelected int
	menuSelected     int

	openShow *localstream.ShowInfo

	selectedElement goi.Selection
}

func NewApp(c *config.Config) *App {
	return &App{
		config:           c,
		lastMenuSelected: -1,
	}
}

func (a *App) Draw(ui *goi.UI) {
	activeServer := a.config.ActiveServer()

	// draw server selection
	if activeServer == nil || a.page == PageServerSelection {
		a.page = PageServerSelection
		a.lclient = nil
		a.drawServerSelection(ui)
		return
	}

	// if no localstream client created yet -> create it
	if a.lclient == nil {
		a.lclient = localstream.NewLocalstream(activeServer.Address)
	}

	// if no profile selected
	if a.selectedProfile == nil || a.page == PageProfileSelection {
		a.drawServerProfileSelection(ui)
		return
	}

	// login
	if !a.lclient.LoggedIn() {
		err := a.lclient.Login(a.selectedProfile.Username)
		if err != nil {
			panic(err)
		}
	}

	// when menu changes -> load data
	if a.lastMenuSelected != a.menuSelected {
		fmt.Println("menu changed to", a.menuSelected)

		// home
		switch a.menuSelected {
		case 0:
			fmt.Println("Home loading")
		}

		a.lastMenuSelected = a.menuSelected
	}

	a.drawTopMenu(ui)
	a.drawContent(ui)
}

func (a *App) drawContent(ui *goi.UI) {
	switch a.menuSelected {
	case 0:
		ui.Label("Home")
		a.drawShows(ui)
	case 1:
		ui.Label("Shows")
		a.drawShows(ui)
	case 2:
		ui.Label("Movies")
	case 3:
		ui.Label("Collections")
	}
}

func (a *App) drawTopMenu(ui *goi.UI) {
	prev := ui.Theme.Gap
	ui.Theme.Gap = 35
	u := ui.Split(goi.Flex(1), goi.Fixed(600), goi.Flex(1))
	ui.Theme.Gap = prev

	u[0].IconLabel(assets.LogoIcon, "ocalstream", goi.LabelStyle{
		IconSize: 48,
		IconGap:  2,
	})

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
		if u.Button("change_server", "Change Server", u.DangerButton()) {
			a.config.SetActiveServer(context.Background(), uuid.Nil())
		}
	})
}
