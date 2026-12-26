package app

import (
	"fmt"

	"github.com/loissascha/goi"
)

func (a *App) drawMovies(u *goi.UI) {
	movies, revision := a.lclient.Movies()
	id := a.drawPosterGrid(u, "movies_grid", &a.movieGrid, len(movies), revision, func(i int) poster {
		movie := movies[i]
		p := poster{id: movie.ID, title: movie.Name, url: movie.MediumImageUrl}
		if movie.Position > 0 {
			p.progress = float32(movie.Percentage) / 100
		}
		return p
	})
	if id != "" {
		a.openMovieID(id)
	}
}

func (a *App) openMovieID(id string) {
	movie := a.lclient.Movie(id)
	if movie != nil {
		a.router.Push(fmt.Sprintf("%s/%s", PathMovies, id))
	}
}
