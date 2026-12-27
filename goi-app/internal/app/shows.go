package app

import (
	"fmt"

	"github.com/loissascha/goi"
)

func (a *App) drawShows(u *goi.UI) {
	shows, revision := a.lclient.Shows()

	split := u.Split(goi.Flex(1), goi.Fixed(40))

	id := a.drawPosterGrid(split[0], "shows_grid", &a.showGrid, len(shows), revision, func(i int) poster {
		show := shows[i]
		return poster{id: show.ID, title: show.Name, url: show.MediumImageUrl}
	})
	if id != "" {
		a.openShowID(id)
	}

	sp2 := split[1].SplitVertical(goi.Flex(1), goi.Dynamic(), goi.Flex(1))
	a.drawAlphabetButtons(sp2[1])
}

func (a *App) openShowID(id string) {
	show := a.lclient.Show(id)
	if show != nil {
		a.router.Push(fmt.Sprintf("%s/%s", PathShows, id))
	}
}
