package pages

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type Shows struct {
	lifecycle
	*app.AppContext
	grid posterGrid
}

func (a *Shows) Run(u *goi.UI) {
	shows, revision := a.LClient.Shows()

	id := drawLibrary(a.AppContext, u, "shows_grid", &a.grid, len(shows), revision, func(i int) poster {
		show := shows[i]
		return poster{id: show.ID, title: show.Name, year: show.Year, url: show.MediumImageUrl}
	})
	if id != "" {
		a.SwitchPage(path.WithID(path.Shows, id))
	}
}
