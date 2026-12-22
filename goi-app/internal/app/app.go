package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type page int

const (
	PageMainArea     page = 10
	PageShowDetails  page = 20
	PageMovieDetails page = 20
)

type App struct {
	config  *config.Config
	lclient *localstream.Localstream

	serverSelection
	profileSelection

	// state machine for pages
	page page

	// top menu selection
	lastMenuSelected int
	menuSelected     int

	// open elements on detail pages
	openShow *localstream.ShowInfo

	// selected show element
	selectedShowElement goi.Selection
}

func NewApp(c *config.Config) *App {
	return &App{
		config:           c,
		page:             PageMainArea,
		lastMenuSelected: -1,
	}
}

func (a *App) draw(ui *goi.UI) {
	activeServer := a.config.ActiveServer()

	if activeServer == nil {
		a.drawServerSelection(ui)
		return
	}

	if a.selectedProfile == nil {
		a.drawServerProfileSelection(ui)
		return
	}

	a.drawTopMenu(ui)

	switch a.page {
	case PageMainArea:
		a.drawMainAreaContent(ui)
	case PageShowDetails:
		ui.Label(fmt.Sprintf("%s", a.openShow.Name))
	}
}

func (a *App) update() {
	activeServer := a.config.ActiveServer()
	if activeServer == nil {
		a.lclient = nil
		return
	}

	// if no localstream client created yet -> create it
	if a.lclient == nil {
		a.lclient = localstream.NewLocalstream(activeServer.Address)
	}

	// wait until profile is selected
	if a.selectedProfile == nil {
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
			a.page = PageMainArea
		case 1:
			a.page = PageMainArea
		case 2:
			a.page = PageMainArea
		case 3:
			a.page = PageMainArea
		case int(PageShowDetails):
			a.page = PageShowDetails
		}

		a.lastMenuSelected = a.menuSelected
	}
}

func (a *App) Run(ui *goi.UI) {
	a.update()
	a.draw(ui)
}

func (a *App) drawMainAreaContent(ui *goi.UI) {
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
