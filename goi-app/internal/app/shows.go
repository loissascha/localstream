package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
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

	result := drawGrid(u, "shows_grid", u.AvailableHeight(), a.showCollection, &a.selectedShowElement, func(u *goi.UI, cc goi.CollectionCell) {
		u.Theme.Gap = 0
		show := a.lclient.Show(cc.Item.ID)
		if show != nil {
			if show.MediumImageUrl != "" {
				image := a.imageCache.GetCachedWebImage(show.MediumImageUrl)
				u.ImageRatio(image, 2.0/3, goi.ImageContain)
			}
		}
		u.Label(cc.Item.Label, goi.LabelStyle{
			Align:  goi.AlignCenter,
			Wrap:   true,
			Height: 22,
		})
	})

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
		a.router.Push(fmt.Sprintf("%s/%s", PathShows, id))
	}
}
