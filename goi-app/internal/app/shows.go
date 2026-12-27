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

	transparent := goi.Color{R: 1, A: 0}
	split[1].ScrollArea("alphabet_scroll", split[1].AvailableHeight(), &a.alphabetScroll, func(u *goi.UI) {
		u.Theme.Height = 15
		u.Theme.Gap = 4

		contentHeight := 26*u.Theme.Height + 25*u.Theme.Gap
		padding := max(0, (u.AvailableHeight()-contentHeight)/2)

		u.Space(padding)
		a.drawAlphabetButtons(u)
	}, goi.ScrollbarStyle{
		Track:      goi.Solid(transparent),
		Thumb:      transparent,
		HoverThumb: transparent,
		Width:      0,
	})
}

func (a *App) openShowID(id string) {
	show := a.lclient.Show(id)
	if show != nil {
		a.router.Push(fmt.Sprintf("%s/%s", PathShows, id))
	}
}
