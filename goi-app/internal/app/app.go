package app

import (
	"context"
	"fmt"
	"image"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/pages/home"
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
	config   *config.Config
	lclient  *localstream.Localstream
	loginErr error
	router   *goi.Router

	apx *app.AppContext

	serverSelection

	imageCache *cache.ImageCache

	movieGrid posterGrid
	showGrid  posterGrid

	// video playback
	playback *playback

	alphabetScroll float32

	protectedRoutes map[string]Route
}

type Route interface {
	OnEnter()
	Run(u *goi.UI)
	OnLeave()
}

func NewApp(c *config.Config, router *goi.Router) *App {
	a := &App{
		config: c,
		router: router,
		apx: &app.AppContext{
			Config: c,
		},
		protectedRoutes: map[string]Route{},
	}
	a.protectedRoutes[PathHome] = home.NewHomePage(a, a.apx)
	return a
}

func (a *App) draw(u *goi.UI, waker goi.Waker) {
	if a.imageCache == nil {
		a.imageCache = cache.NewImageCache(3, waker)
		a.apx.ImageCache = a.imageCache
	}
	if a.router.Changed() {
		a.imageCache.Prefetch(nil, image.Point{})
	}
	u.Theme.Padding = 16
	if a.playback != nil && a.router.Path() != a.playback.path {
		a.closePlayer()
	}

	path := a.router.Path()
	protPath, found := a.protectedRoutes[path]
	if found {
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			protPath.Run(u)
		})
	} else {
		switch path {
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
			}
		}
	}

}

func (a *App) goToServerSelectionIfNoActiveServer() bool {
	// if no server active -> go to server selection
	activeServer := a.config.ActiveServer()
	if activeServer == nil {
		a.router.Push(PathServerSelection)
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
	// A page update can redirect to a different page drawn in this same frame.
	server := a.config.ActiveServer()
	profile := a.config.ActiveProfile()
	if server == nil {
		a.lclient = nil
		a.loginErr = nil
	} else {
		if a.lclient == nil || (profile == "" && a.lclient.LoggedIn()) {
			a.lclient = localstream.NewLocalstream(server.Address)
			a.lclient.OnLibraryChanged = waker.RequestRedraw
			a.apx.LClient = a.lclient
		}
		if profile != "" && !a.lclient.LoggedIn() {
			if a.loginErr == nil {
				a.loginErr = a.lclient.Login(profile)
			}
			if a.loginErr != nil {
				return
			}
		}
	}

	switch a.router.Path() {
	case PathServerSelection:
		a.updateServerSelection()
	case PathProfileSelection:
		a.updateServerProfileSelection()
	case PathProfileCreation:
		a.updateServerProfileCreation()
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
	if a.loginErr != nil {
		ui.Label("Login failed: " + a.loginErr.Error())
		if ui.Button("retry-login", "Retry") {
			a.loginErr = nil
		}
		if ui.Button("change-profile", "Change Profile") {
			a.config.SetActiveProfile(context.Background(), "")
			a.loginErr = nil
		}
		return
	}
	a.draw(ui, ui.Waker())
}

func Padding(u *goi.UI, padding float32, layout func(*goi.UI)) {
	u.Panel(goi.PanelStyle{
		Background: goi.Solid(goi.Color{}),
		Padding:    padding,
	}, layout)
}

func (a *App) SwitchPage(newPage string) {
	a.router.Push(newPage)
}
