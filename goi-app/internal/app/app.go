package app

import (
	"context"
	"image"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/icons"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/config"
	uiapp "github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type App struct {
	apx              *uiapp.AppContext
	router           *goi.Router
	routes           []route
	active           *visit
	session          session
	playback         *playback
	settingsOpen     bool
	pendingMenuFocus string
}

func NewApp(c *config.Config, router *goi.Router) *App {
	a := &App{router: router}
	a.apx = &uiapp.AppContext{Config: c, App: a, Icons: icons.Lucide()}
	a.routes = a.registerRoutes()
	return a
}

func (a *App) leave() {
	a.settingsOpen = false
	if a.active != nil {
		a.active.page.OnLeave()
		a.active = nil
	}
}

// Close also covers quitting the application while a video is playing.
func (a *App) Close() {
	a.leave()
	if a.playback != nil {
		a.closePlayer()
	}
}

// Activate exactly one visit before drawing. This also handles native Back and
// Forward, which move the router without going through a button callback.
func (a *App) update(waker goi.Waker) {
	a.apx.Waker = waker
	if !a.syncSession() {
		a.leave()
		return
	}
	v, _ := a.router.State().(*visit)
	// Back can supersede an opened player before it gets its first frame.
	if a.playback != nil && a.playback.path != a.router.Path() && (a.active == nil || a.active.layout != fullscreen) {
		a.closePlayer()
	}
	if v != nil && v == a.active && a.redirect(v.route) == "" {
		return
	}
	a.leave()
	r, id := a.resolve(a.router)
	if target := a.redirect(r); target != "" {
		if err := a.SwitchPage(target); err != nil {
			return
		}
		r, id = a.resolve(a.router)
		v = nil
	}
	if a.apx.ImageCache != nil {
		a.apx.ImageCache.Prefetch(nil, image.Point{})
	}
	if v == nil || v.session != a.session.generation {
		v = &visit{page: r.newPage(id), route: r, session: a.session.generation}
		a.router.SetState(v)
	}
	a.active = v
	v.page.OnEnter()
}

func (a *App) Run(u *goi.UI) {
	if a.apx.ImageCache == nil {
		a.apx.ImageCache = cache.NewImageCache(3, u.Waker())
	}
	a.update(u.Waker())
	if a.active == nil || a.active.layout != mainLayout {
		a.pendingMenuFocus = ""
	}
	if a.active == nil {
		a.drawLayout(u, setup, func(u *goi.UI) {
			if a.session.err == nil {
				u.Label("Signing in…")
				return
			}
			u.Label("Login failed: " + a.session.err.Error())
			if u.Button("retry-login", "Retry") {
				a.session.err = nil
				u.RequestRedraw()
			}
			if u.Button("change-profile", "Change Profile") {
				a.apx.Config.SetActiveProfile(context.Background(), "")
				a.SwitchPage(path.ProfileSelection)
				u.RequestRedraw()
			}
		})
		return
	}
	a.drawLayout(u, a.active.layout, a.active.page.Run)
}
