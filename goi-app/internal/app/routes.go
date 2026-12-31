package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/pages"
	"github.com/loissascha/localstream/goi-app/internal/ui/pages/home"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type Route interface {
	OnEnter()
	Run(*goi.UI)
	OnLeave()
}

type access int

const (
	public access = iota
	requiresServer
	requiresLogin
)

type route struct {
	pattern string
	access  access
	layout  layout
	newPage func(id string) Route
}

// GOI stores one visit per history entry. Retain selection and scroll state
// on Back, but never restore another profile's page data.
type visit struct {
	page Route
	*route
	session uint64
}

func (a *App) registerRoutes() []route {
	ctx := a.apx
	player := func(string) Route { return &playerPage{app: a, playback: a.playback} }
	return []route{
		{path.ServerSelection, public, setup, func(string) Route { return &pages.ServerSelection{AppContext: ctx} }},
		{path.ProfileSelection, requiresServer, setup, func(string) Route { return &pages.ProfileSelection{AppContext: ctx} }},
		{path.ProfileCreation, requiresServer, setup, func(string) Route { return &pages.ProfileCreation{AppContext: ctx} }},
		{path.Home, requiresLogin, mainLayout, func(string) Route { return home.NewHomePage(ctx) }},
		{path.Movies, requiresLogin, mainLayout, func(string) Route { return &pages.Movies{AppContext: ctx} }},
		{path.Shows, requiresLogin, mainLayout, func(string) Route { return &pages.Shows{AppContext: ctx} }},
		{path.Collections, requiresLogin, mainLayout, func(string) Route { return &pages.Collections{AppContext: ctx} }},
		{path.Collections + "/:id", requiresLogin, mainLayout, func(id string) Route { return &pages.Collections{AppContext: ctx, ID: id} }},
		{path.Movies + "/:id", requiresLogin, mainLayout, func(id string) Route { return &pages.MovieDetails{AppContext: ctx, ID: id} }},
		{path.Shows + "/:id", requiresLogin, mainLayout, func(id string) Route { return &pages.ShowDetails{AppContext: ctx, ID: id} }},
		{path.Movies + "/watch/:id", requiresLogin, fullscreen, player},
		{path.Shows + "/watch/:id", requiresLogin, fullscreen, player},
	}
}

func (a *App) resolve(router *goi.Router) (*route, string) {
	for i := range a.routes {
		r := &a.routes[i]
		if params, ok := router.Match(r.pattern); ok {
			return r, params["id"]
		}
	}
	return nil, ""
}

// SwitchPage validates with GOI's own matcher, including escaped IDs. GOI
// schedules a redraw; leave/enter run at the next frame boundary.
func (a *App) SwitchPage(target string) error {
	dest := goi.NewRouter(target)
	r, _ := a.resolve(dest)
	if r == nil || dest.Location() != target {
		return fmt.Errorf("unknown route %q", target)
	}
	if target == a.router.Location() {
		return nil
	}
	navigate := a.router.Push
	// Setup transitions and player exits/advances should not leave a stale
	// login form or a closed player on the back stack.
	from, _ := a.resolve(a.router)
	if from == nil || from.layout == fullscreen || from.access != r.access || from.pattern == path.ProfileCreation {
		navigate = a.router.Replace
	}
	if !navigate(target) {
		return fmt.Errorf("navigation to %q rejected", target)
	}
	return nil
}

func (a *App) back() {
	if !a.router.Back() {
		a.SwitchPage(path.Home)
	}
}
