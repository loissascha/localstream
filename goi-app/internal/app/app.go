package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type page int

const (
	PageMainArea page = 10

	PageShowDetails page = 20

	PageMovieDetails page = 30
	PageMoviePlayer  page = 35
)

type App struct {
	config  *config.Config
	lclient *localstream.Localstream

	serverSelection
	profileSelection

	imageCache *cache.ImageCache

	// state machine for pages
	page page

	// top menu selection
	lastMenuSelected int
	menuSelected     int

	// collections for grid views
	movieCollection         []goi.CollectionItem
	movieCollectionRevision uint64
	showCollection          []goi.CollectionItem
	showCollectionRevision  uint64

	// open elements on detail pages
	openShow  *localstream.ShowInfo
	openMovie *localstream.MovieInfo

	// selected elements
	selectedShowElement  goi.Selection
	selectedMovieElement goi.Selection

	// video playback
	playingVideo *video.Player
}

func NewApp(c *config.Config) *App {
	imageCache := cache.NewImageCache(3)
	return &App{
		config:           c,
		page:             PageMainArea,
		lastMenuSelected: -1,
		movieCollection:  []goi.CollectionItem{},
		showCollection:   []goi.CollectionItem{},
		imageCache:       imageCache,
	}
}

func (a *App) draw(ui *goi.UI) {
	ui.Theme.Padding = 16
	activeServer := a.config.ActiveServer()

	if activeServer == nil {
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawServerSelection(u)
		})
		return
	}

	if a.selectedProfile == nil {
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawServerProfileSelection(u)
		})
		return
	}

	switch a.page {
	case PageMainArea:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			a.drawMainAreaContent(u)
		})
	case PageShowDetails:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			u.Label(fmt.Sprintf("%s", a.openShow.Name))
		})
	case PageMovieDetails:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			a.drawMovieDetails(u)
		})
	case PageMoviePlayer:
		a.drawMoviePlayer(ui)
	}
}

func (a *App) update() {
	activeServer := a.config.ActiveServer()
	if activeServer == nil {
		a.lclient = nil
		a.selectedProfile = nil
		return
	}

	// if no localstream client created yet -> create it
	if a.lclient == nil {
		a.lclient = localstream.NewLocalstream(activeServer.Address)
	}

	// wait until profile is selected
	if a.selectedProfile == nil {
		activeProfile := a.config.ActiveProfile()
		if activeProfile != "" {
			pr, loading := a.lclient.Profiles()
			if loading {
				return
			}
			for _, p := range pr {
				if p.Username == activeProfile {
					a.selectedProfile = &p
				}
			}
		}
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
		case 0: // home
			fmt.Println("Home loading")
		case 1: // shows
		case 2: // movies
		case 3: // collections
		}

		a.lastMenuSelected = a.menuSelected
	}
}

func (a *App) Run(ui *goi.UI) {
	a.update()
	a.draw(ui)
}

func Padding(u *goi.UI, padding float32, layout func(*goi.UI)) {
	u.Panel(goi.PanelStyle{
		Background: goi.Solid(goi.Color{}),
		Padding:    padding,
	}, layout)
}
