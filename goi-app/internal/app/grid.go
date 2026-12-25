package app

import (
	"github.com/loissascha/goi"
)

func drawGrid(u *goi.UI, gridId string, height float32, collection []goi.CollectionItem, selection *goi.Selection, layout func(u *goi.UI, cc goi.CollectionCell)) goi.CollectionResult {

	// fmt.Println("current width:", u.Width)

	GridMinCellWidth := 250

	if u.Width < 1000 {
		GridMinCellWidth = 240
	}
	if u.Width < 450 {
		GridMinCellWidth = 150
	}

	surface := u.Theme.Surface
	u.Theme.Surface = u.Theme.Background
	result := u.GridView(gridId, collection, selection, height, goi.CollectionOptions{
		ActivateOnSingleClick: true,
		AutoRowHeight:         true,
		MinCellWidth:          float32(GridMinCellWidth),
		Style: goi.ListStyle{
			FocusIndicator:  goi.FocusNone,
			KeyboardFocus:   goi.FocusNone,
			HoverBackground: goi.Solid(surface),
		},
		Layout: layout,
	})
	u.Theme.Surface = surface
	return result
}
