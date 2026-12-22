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
	result := u.GridView("elements_grid", items, &a.selectedElement, u.AvailableHeight(), goi.CollectionOptions{
		MinCellWidth: 250,
		Style: goi.ListStyle{
			HoverBackground: goi.Solid(surface),
			RowHeight:       500,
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

	if result.Activated != "" {
		fmt.Println("result.Activated", result.Activated, a.selectedElement.IDs)
		a.openShowID(result.Activated)
	}
	if result.Changed {
		fmt.Println("result.Changed")
	}
}

func (a *App) openShowID(id string) {
	shows := a.lclient.Shows()
	for _, show := range shows {
		if show.ID == id {
			fmt.Println("found show:", show.Name)
		}
	}
}
