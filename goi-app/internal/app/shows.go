package app

import (
	"fmt"

	"github.com/loissascha/goi"
)

func (a *App) drawShows(u *goi.UI) {
	shows := a.lclient.Shows()
	items := []goi.CollectionItem{}
	for _, show := range shows {
		items = append(items, goi.CollectionItem{
			ID:        show.ID,
			Label:     show.Name,
			Thumbnail: show.Image,
		})
	}
	surface := u.Theme.Surface
	u.Theme.Surface = u.Theme.Background
	u.GridView("elements_grid", items, &a.selectedElement, u.AvailableHeight(), goi.CollectionOptions{
		Style: goi.ListStyle{
			HoverBackground: goi.Solid(surface),
		},
		Layout: func(u *goi.UI, cc goi.CollectionCell) {
			u.Image(cc.Item.Thumbnail, 50, goi.ImageCover)
			u.Label(fmt.Sprintf("ID: %s", cc.Item.ID))
			u.Label(fmt.Sprintf("%s", cc.Item.Label))
		},
	})
	u.Theme.Surface = surface
}
