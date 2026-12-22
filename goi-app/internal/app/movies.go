package app

import (
	"fmt"

	"github.com/loissascha/goi"
)

func (a *App) drawMovies(u *goi.UI) {
	movies := a.lclient.Movies()
	items := []goi.CollectionItem{}
	for _, movie := range movies {
		items = append(items, goi.CollectionItem{
			ID:        movie.ID,
			Label:     movie.Name,
			Thumbnail: movie.Image,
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
			u.Image(cc.Item.Thumbnail, 400, goi.ImageContain)
			u.Label(fmt.Sprintf("%s", cc.Item.Label), goi.LabelStyle{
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
	movies := a.lclient.Movies()
	for _, movie := range movies {
		if movie.ID == id {
			a.openMovie = movie
			a.page = PageMovieDetails
		}
	}
}
