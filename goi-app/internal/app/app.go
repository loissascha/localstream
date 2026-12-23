package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

const (
	PathServerSelection  = "/server-selection"
	PathProfileSelection = "/profile-selection"
	PathHome             = "/home"
	PathShows            = "/shows"
	PathMovies           = "/movies"
	PathCollections      = "/collections"
)

type App struct {
	config  *config.Config
	lclient *localstream.Localstream
	router  *goi.Router

	serverSelection
	profileSelection

	imageCache *cache.ImageCache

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

func NewApp(c *config.Config, router *goi.Router) *App {
	imageCache := cache.NewImageCache(3)
	return &App{
		config:           c,
		router:           router,
		lastMenuSelected: -1,
		movieCollection:  []goi.CollectionItem{},
		showCollection:   []goi.CollectionItem{},
		imageCache:       imageCache,
	}
}

func (a *App) draw(ui *goi.UI) {
	ui.Theme.Padding = 16

	switch a.router.Path() {
	case PathServerSelection:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawServerSelection(u)
		})
	case PathProfileSelection:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawServerProfileSelection(u)
		})
	case PathHome:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			ui.Label("Home")
		})
	case PathShows:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			a.drawShows(ui)
		})
	case PathMovies:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			a.drawMovies(ui)
		})
	case PathCollections:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			ui.Label("Collections")
		})
	default:
		Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			ui.Label(a.router.Path())
			ui.Label("Page not found")
		})
	}

	// switch a.page {
	// case PageMainArea:
	// case PageShowDetails:
	// 	Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
	// 		a.drawTopMenu(u)
	// 		u.Label(fmt.Sprintf("%s", a.openShow.Name))
	// 	})
	// case PageMovieDetails:
	// 	Padding(ui, ui.Theme.Padding, func(u *goi.UI) {
	// 		a.drawTopMenu(u)
	// 		a.drawMovieDetails(u)
	// 	})
	// case PageMoviePlayer:
	// 	a.drawMoviePlayer(ui)
	// }
}

func (a *App) update() {

	// if no server active -> go to server selection
	activeServer := a.config.ActiveServer()
	if activeServer == nil {
		a.lclient = nil
		a.selectedProfile = nil
		a.router.Push(PathServerSelection)
		return
	}
	// if server active but on server selection screen -> go to path selection
	if a.router.Path() == PathServerSelection {
		a.router.Push(PathProfileSelection)
	}

	// if no localstream client created yet -> create it
	if a.lclient == nil {
		a.lclient = localstream.NewLocalstream(activeServer.Address)
	}

	// if no profile selected -> profile selection screen
	if a.selectedProfile == nil {
		a.router.Push(PathProfileSelection)

		activeProfile := a.config.ActiveProfile()
		if activeProfile != "" {
			pr, loading := a.lclient.Profiles()
			if loading {
				return
			}
			for _, p := range pr {
				if p.Username == activeProfile {
					a.selectedProfile = &p
					return
				}
			}
		}
		return
	}
	// if profile selected but on selection path -> go to home
	if a.router.Path() == PathProfileSelection {
		a.router.Push(PathHome)
	}

	// if the profile is not logged in yet in the localstream client -> do it here
	if !a.lclient.LoggedIn() {
		err := a.lclient.Login(a.selectedProfile.Username)
		if err != nil {
			panic(err)
		}
	}

	// when menu changes -> load data
	if a.lastMenuSelected != a.menuSelected {
		fmt.Println("menu changed to", a.menuSelected)

		switch a.menuSelected {
		case 0: // home
			a.router.Push("/home")
		case 1: // shows
			a.router.Push("/shows")
		case 2: // movies
			a.router.Push("/movies")
		case 3: // collections
			a.router.Push("/collections")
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
