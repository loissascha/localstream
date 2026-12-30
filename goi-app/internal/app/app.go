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
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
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
	a.protectedRoutes[path.Home] = home.NewHomePage(a, a.apx)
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

	pth := a.router.Path()
	protPath, found := a.protectedRoutes[pth]
	if found {
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			protPath.Run(u)
		})
	} else {
		switch pth {
		case path.ServerSelection:
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawServerSelection(u)
			})
		case path.ProfileSelection:
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawServerProfileSelection(u)
			})
		case path.ProfileCreation:
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawServerProfileCreation(u)
			})
		case path.Shows:
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawTopMenu(u)
				a.drawShows(u)
			})
		case path.Movies:
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawTopMenu(u)
				a.drawMovies(u)
			})
		case path.Collections:
			Padding(u, u.Theme.Padding, func(u *goi.UI) {
				a.drawTopMenu(u)
				if a.router.Path() == path.Collections {
					a.drawCollections(u, "")
				}
			})
		default:
			_, moviePlayer := a.router.Match(path.Movies + "/watch/:id")
			_, episodePlayer := a.router.Match(path.Shows + "/watch/:id")
			if moviePlayer || episodePlayer {
				a.drawPlayer(u)
			} else if p, ok := a.router.Match(path.Collections + "/:id"); ok {
				path := a.router.Path()
				Padding(u, u.Theme.Padding, func(u *goi.UI) {
					a.drawTopMenu(u)
					if a.router.Path() == path {
						a.drawCollections(u, p["id"])
					}
				})
			} else if p, ok := a.router.Match(fmt.Sprintf("%s/:id", path.Movies)); ok { // movie details
				Padding(u, u.Theme.Padding, func(u *goi.UI) {
					a.drawTopMenu(u)
					a.drawMovieDetails(u, p["id"])
				})
			} else if p, ok := a.router.Match(fmt.Sprintf("%s/:id", path.Shows)); ok { // show details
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
		a.router.Push(path.ServerSelection)
		return true
	}
	return false
}

func (a *App) goToProfileSelectionIfNoAtiveProfile() bool {
	activeProfile := a.config.ActiveProfile()
	if activeProfile == "" {
		a.router.Push(path.ProfileSelection)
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
	case path.ServerSelection:
		a.updateServerSelection()
	case path.ProfileSelection:
		a.updateServerProfileSelection()
	case path.ProfileCreation:
		a.updateServerProfileCreation()
	case path.Shows:
		a.updateShows()
	case path.Movies:
		a.updateMovies()
	case path.Collections:
		a.updateCollections()
	default:
		_, moviePlayer := a.router.Match(path.Movies + "/watch/:id")
		_, episodePlayer := a.router.Match(path.Shows + "/watch/:id")
		if moviePlayer || episodePlayer { // player
			a.updatePlayer()
		} else if _, ok := a.router.Match(path.Collections + "/:id"); ok { // collection details
			a.updateCollectionDetails()
		} else if _, ok := a.router.Match(fmt.Sprintf("%s/:id", path.Movies)); ok { // movie details
			a.updateMovieDetails()
		} else if _, ok := a.router.Match(fmt.Sprintf("%s/:id", path.Shows)); ok { // show details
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

func (a *App) SwitchPage(newPage string) error {
	r, found := a.protectedRoutes[newPage]
	if !found {
		return fmt.Errorf("route not found")
	}
	oldRoute, _ := a.protectedRoutes[a.router.Path()]
	oldRoute.OnLeave()
	a.router.Push(newPage)
	r.OnEnter()
	return nil
}
