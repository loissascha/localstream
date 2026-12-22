package app

import (
	"github.com/loissascha/goi"
)

func (a *App) drawMovies(u *goi.UI) {
	movies := a.lclient.Movies()
	items := make([]goi.CollectionItem, 0, len(movies))
	for _, movie := range movies {
		items = append(items, goi.CollectionItem{
			ID:    movie.ID,
			Label: movie.Name,
		})
	}
	surface := u.Theme.Surface
	focus := u.Theme.FocusIndicator
	u.Theme.Surface = u.Theme.Background
	u.Theme.FocusIndicator = goi.FocusNone
	result := u.GridView("movie_elements_grid", items, &a.selectedMovieElement, u.AvailableHeight(), goi.CollectionOptions{
		ActivateOnSingleClick: true,
		MinCellWidth:          ELEMENTS_GRID_MIN_CELL_WIDTH,
		Style: goi.ListStyle{
			HoverBackground: goi.Solid(surface),
			RowHeight:       ELEMENTS_GRID_ROW_HEIGHT,
		},
		Layout: func(u *goi.UI, cc goi.CollectionCell) {
			u.Theme.Gap = 0
			movie := a.lclient.Movie(cc.Item.ID)
			if movie != nil {
				image := a.getCachedWebImage(movie.MediumImageUrl)
				u.Image(image, 400, goi.ImageContain)
			}
			u.Label(cc.Item.Label, goi.LabelStyle{
				Align: goi.AlignCenter,
			})
		},
	})
	u.Theme.Surface = surface
	u.Theme.FocusIndicator = focus

	if result.Activated != "" {
		a.openMovieID(result.Activated)
	}
}

func (a *App) openMovieID(id string) {
	movie := a.lclient.Movie(id)
	if movie != nil {
		a.openMovie = movie
		a.page = PageMovieDetails
	}
}
