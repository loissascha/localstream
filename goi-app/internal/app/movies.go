package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

func (a *App) buildMovieCollection(movies []*localstream.MovieInfo, revision uint64) {
	items := make([]goi.CollectionItem, 0, len(movies))
	for _, movie := range movies {
		items = append(items, goi.CollectionItem{
			ID:    movie.ID,
			Label: movie.Name,
		})
	}
	a.movieCollection = items
	a.movieCollectionRevision = revision
}

func (a *App) drawMovies(u *goi.UI) {
	movies, revision := a.lclient.Movies()
	if revision != a.movieCollectionRevision {
		a.buildMovieCollection(movies, revision)
	}

	result := drawGrid(u, "movies_grid", u.AvailableHeight(), a.movieCollection, &a.selectedMovieElement, func(u *goi.UI, cc goi.CollectionCell) {
		u.Theme.Gap = 0
		movie := a.lclient.Movie(cc.Item.ID)
		if movie != nil {
			if movie.MediumImageUrl != "" {
				image := a.imageCache.GetCachedWebImage(movie.MediumImageUrl)
				u.ImageRatio(image, 2.0/3, goi.ImageContain)
			}
			if movie.Position > 0 {
				u.Progress(float32(movie.Percentage) / 100)
			}
		}
		u.Label(cc.Item.Label, goi.LabelStyle{
			Align:  goi.AlignCenter,
			Wrap:   true,
			Height: 22,
		})
	})

	if result.Activated != "" {
		a.openMovieID(result.Activated)
	}
}

func (a *App) openMovieID(id string) {
	movie := a.lclient.Movie(id)
	if movie != nil {
		a.router.Push(fmt.Sprintf("%s/%s", PathMovies, id))
	}
}
