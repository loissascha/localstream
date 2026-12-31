package pages

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type Movies struct {
	lifecycle
	*app.AppContext
	grid posterGrid
}

func (a *Movies) Run(u *goi.UI) {
	movies, revision := a.LClient.Movies()

	id := drawLibrary(a.AppContext, u, "movies_grid", &a.grid, len(movies), revision, func(i int) poster {
		movie := movies[i]
		p := poster{id: movie.ID, title: movie.Name, year: movie.Year, url: movie.MediumImageUrl}
		if movie.Position > 0 {
			p.progress = float32(movie.Percentage) / 100
		}
		return p
	})
	if id != "" {
		a.SwitchPage(path.WithID(path.Movies, id))
	}
}
