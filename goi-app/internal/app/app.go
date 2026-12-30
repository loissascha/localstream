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

func (a *App) draw(u *goi.UI, waker goi.Waker) {
	if a.imageCache == nil {
		a.imageCache = cache.NewImageCache(3, waker)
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
			a.drawServerProfileSelection(u, waker)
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

func (a *App) goToServerSelectionIfNoActiveServer() bool {
	// if no server active -> go to server selection
	activeServer := a.config.ActiveServer()
	if activeServer == nil {
		a.lclient = nil
		a.router.Push(PathServerSelection)
		return true
	}
	if a.lclient == nil {
		return true
	}
	return false
}

func (a *App) goToProfileSelectionIfNoAtiveProfile() bool {
	activeProfile := a.config.ActiveProfile()
	if activeProfile == "" {
		a.router.Push(PathProfileSelection)
		return true
	}
	return false
}

func (a *App) update(waker goi.Waker) {
	switch a.router.Path() {
	case PathServerSelection:
		a.updateServerSelection()
	case PathProfileSelection:
		a.updateServerProfileSelection()
	case PathProfileCreation:
		a.updateServerProfileCreation()
	case PathHome:
		a.updateHome()
	case PathShows:
		a.updateShows()
	case PathMovies:
		a.updateMovies()
	case PathCollections:
		a.updateCollections()
	default:
		_, moviePlayer := a.router.Match(PathMovies + "/watch/:id")
		_, episodePlayer := a.router.Match(PathShows + "/watch/:id")
		if moviePlayer || episodePlayer { // player
			a.updatePlayer()
		} else if _, ok := a.router.Match(PathCollections + "/:id"); ok { // collection details
			a.updateCollectionDetails()
		} else if _, ok := a.router.Match(fmt.Sprintf("%s/:id", PathMovies)); ok { // movie details
			a.updateMovieDetails()
		} else if _, ok := a.router.Match(fmt.Sprintf("%s/:id", PathShows)); ok { // show details
			a.updateShowDetails()
		}
	}
}

func (a *App) Run(ui *goi.UI) {
	a.update(ui.Waker())
	a.draw(ui, ui.Waker())
}

func Padding(u *goi.UI, padding float32, layout func(*goi.UI)) {
	u.Panel(goi.PanelStyle{
		Background: goi.Solid(goi.Color{}),
		Padding:    padding,
	}, layout)
}
