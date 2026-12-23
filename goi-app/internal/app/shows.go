package app

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

const (
	ELEMENTS_GRID_MIN_CELL_WIDTH = 250
	ELEMENTS_GRID_ROW_HEIGHT     = 500
)

func (a *App) buildShowsCollection(shows []*localstream.ShowInfo, revision uint64) {
	items := make([]goi.CollectionItem, 0, len(shows))
	for _, show := range shows {
		items = append(items, goi.CollectionItem{
			ID:    show.ID,
			Label: show.Name,
		})
	}
	a.showCollection = items
	a.showCollectionRevision = revision
}

func (a *App) drawShows(u *goi.UI) {
	shows, revision := a.lclient.Shows()
	if revision != a.showCollectionRevision {
		a.buildShowsCollection(shows, revision)
	}

	surface := u.Theme.Surface
	focus := u.Theme.FocusIndicator
	u.Theme.Surface = u.Theme.Background
	u.Theme.FocusIndicator = goi.FocusNone
	result := u.GridView("show_elements_grid", a.showCollection, &a.selectedShowElement, u.AvailableHeight(), goi.CollectionOptions{
		ActivateOnSingleClick: true,
		MinCellWidth:          ELEMENTS_GRID_MIN_CELL_WIDTH,
		Style: goi.ListStyle{
			HoverBackground: goi.Solid(surface),
			RowHeight:       ELEMENTS_GRID_ROW_HEIGHT,
		},
		Layout: func(u *goi.UI, cc goi.CollectionCell) {
			u.Theme.Gap = 0
			show := a.lclient.Show(cc.Item.ID)
			if show != nil {
				image := a.imageCache.GetCachedWebImage(show.MediumImageUrl)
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
		a.openShowID(result.Activated)
	}
	// if result.Changed {
	// 	fmt.Println("result.Changed")
	// }
}

func (a *App) openShowID(id string) {
	show := a.lclient.Show(id)
	if show != nil {
		a.openShow = show
		a.page = PageShowDetails
	}
}
