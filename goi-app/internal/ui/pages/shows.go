package pages

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type Shows struct {
	lifecycle
	*app.AppContext
	grid           posterGrid
	alphabetScroll float32
}

func (a *Shows) Run(u *goi.UI) {
	shows, revision := a.LClient.Shows()

	split := u.Split(goi.Flex(1), goi.Fixed(40))

	id := drawPosterGrid(a.AppContext, split[0], "shows_grid", &a.grid, len(shows), revision, func(i int) poster {
		show := shows[i]
		return poster{id: show.ID, title: show.Name, year: show.Year, url: show.MediumImageUrl}
	})
	if id != "" {
		a.SwitchPage(path.WithID(path.Shows, id))
	}

	drawAlphabet(split[1], &a.alphabetScroll)
}
