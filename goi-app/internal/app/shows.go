package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func (a *App) updateShows() {
	if a.goToServerSelectionIfNoActiveServer() {
		return
	}
	if a.goToProfileSelectionIfNoAtiveProfile() {
		return
	}
}

func (a *App) drawShows(u *goi.UI) {
	shows, revision := a.lclient.Shows()

	split := u.Split(goi.Flex(1), goi.Fixed(40))

	id := a.drawPosterGrid(split[0], "shows_grid", &a.showGrid, len(shows), revision, func(i int) poster {
		show := shows[i]
		return poster{id: show.ID, title: show.Name, year: show.Year, url: show.MediumImageUrl}
	})
	if id != "" {
		a.OpenShowID(id)
	}

	split[1].ScrollArea("alphabet_scroll", split[1].AvailableHeight(), &a.alphabetScroll, func(u *goi.UI) {
		u.Theme.Height = 15
		u.Theme.Gap = 4

		contentHeight := 26*u.Theme.Height + 25*u.Theme.Gap
		padding := max(0, (u.AvailableHeight()-contentHeight)/2)

		u.Space(padding)
		a.drawAlphabetButtons(u)
	}, goi.ScrollbarStyle{
		Hidden: true,
	})
}

func (a *App) OpenShowID(id string) {
	show := a.lclient.Show(id)
	if show != nil {
		a.router.Push(fmt.Sprintf("%s/%s", path.Shows, id))
	}
}
