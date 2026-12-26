package app

import (
	"fmt"

	"github.com/loissascha/goi"
)

func (a *App) drawShows(u *goi.UI) {
	shows, revision := a.lclient.Shows()
	id := a.drawPosterGrid(u, "shows_grid", &a.showGrid, len(shows), revision, func(i int) poster {
		show := shows[i]
		return poster{id: show.ID, title: show.Name, url: show.MediumImageUrl}
	})
	if id != "" {
		a.openShowID(id)
	}
}

func (a *App) openShowID(id string) {
	show := a.lclient.Show(id)
	if show != nil {
		a.router.Push(fmt.Sprintf("%s/%s", PathShows, id))
	}
}
