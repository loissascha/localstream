package app

import (
	"fmt"
	"image"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

const (
	PathServerSelection  = "/server-selection"
	PathProfileSelection = "/profile-selection"
	PathProfileCreation  = "/profile-creation"
	PathHome             = "/"
	PathShows            = "/shows"
	PathMovies           = "/movies"
	PathCollections      = "/collections"
)

type App struct {
	config  *config.Config
	lclient *localstream.Localstream
	router  *goi.Router

	serverSelection

	imageCache *cache.ImageCache

	movieGrid posterGrid
	showGrid  posterGrid

	// video playback
	playback *playback

	alphabetScroll float32
}

func NewApp(c *config.Config, router *goi.Router) *App {
	return &App{
		config: c,
		router: router,
	}
}

func (a *App) draw(u *goi.UI) {
	if a.imageCache == nil {
		a.imageCache = cache.NewImageCache(3, u.Waker())
	}
	if a.router.Changed() {
		a.imageCache.Prefetch(nil, image.Point{})
	}
	u.Theme.Padding = 16
	if a.playback != nil && a.router.Path() != a.playback.path {
		a.closePlayer()
	}

	switch a.router.Path() {
	case PathServerSelection:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawServerSelection(u)
		})
	case PathProfileSelection:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawServerProfileSelection(u)
		})
	case PathProfileCreation:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawServerProfileCreation(u)
		})
	case PathHome:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			a.drawHome(u)
		})
	case PathShows:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			a.drawShows(u)
		})
	case PathMovies:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			a.drawMovies(u)
		})
	case PathCollections:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			if a.router.Path() == PathCollections {
				a.drawCollections(u, "")
			}
		})
	default:
		_, moviePlayer := a.router.Match(PathMovies + "/watch/:id")
		_, episodePlayer := a.router.Match(PathShows + "/watch/:id")
		if moviePlayer || episodePlayer {
			a.drawPlayer(u)
		} else if p, ok := a.router.Match(PathCollections + "/:id"); ok {
			path := a.router.Path()
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawTopMenu(u)
				if a.router.Path() == path {
					a.drawCollections(u, p["id"])
				}
			})
		} else if p, ok := a.router.Match(fmt.Sprintf("%s/:id", PathMovies)); ok { // movie details
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawTopMenu(u)
				a.drawMovieDetails(u, p["id"])
			})
		} else if p, ok := a.router.Match(fmt.Sprintf("%s/:id", PathShows)); ok { // show details
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawTopMenu(u)
				a.drawShowDetails(u, p["id"])
			})
		} else {
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawTopMenu(u)
				u.Label(a.router.Path())
				u.Label("Page not found")
			})
		}
	}
}

func (a *App) update(waker goi.Waker) {

	// if no server active -> go to server selection
	activeServer := a.config.ActiveServer()
	if activeServer == nil {
		a.lclient = nil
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
		a.lclient.OnLibraryChanged = waker.RequestRedraw
	}

	// if no profile selected -> profile selection screen
	activeProfile := a.config.ActiveProfile()
	if activeProfile == "" {
		switch a.router.Path() {
		case PathProfileSelection:
		case PathProfileCreation:
		default:
			a.router.Push(PathProfileSelection)
		}
		return
	}
	// if profile selected but on selection path -> go to home
	if a.router.Path() == PathProfileSelection || a.router.Path() == PathProfileCreation {
		a.router.Push(PathHome)
	}

	// if the profile is not logged in yet in the localstream client -> do it here
	if !a.lclient.LoggedIn() {
		err := a.lclient.Login(activeProfile)
		if err != nil {
			panic(err)
		}
	}
}

func (a *App) Run(ui *goi.UI) {
	a.update(ui.Waker())
	a.draw(ui)
}

func Padding(u *goi.UI, padding float32, layout func(*goi.UI)) {
	u.Panel(goi.PanelStyle{
		Background: goi.Solid(goi.Color{}),
		Padding:    padding,
	}, layout)
}
