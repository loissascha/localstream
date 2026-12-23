package app

import (
	"fmt"

	"github.com/loissascha/goi"
)

func drawGrid(u *goi.UI, collection []goi.CollectionItem, selection *goi.Selection, layout func(u *goi.UI, cc goi.CollectionCell)) goi.CollectionResult {

	fmt.Println("current width:", u.Width)

	GridMinCellWidth := 250
	GridRowHeight := 500

	if u.Width < 1000 {
		GridMinCellWidth = 240
		GridRowHeight = 400
	}
	if u.Width < 450 {
		GridMinCellWidth = 150
		GridRowHeight = 250
	}

	surface := u.Theme.Surface
	u.Theme.Surface = u.Theme.Background
	result := u.GridView("show_elements_grid", collection, selection, u.AvailableHeight(), goi.CollectionOptions{
		ActivateOnSingleClick: true,
		MinCellWidth:          float32(GridMinCellWidth),
		Style: goi.ListStyle{
			FocusIndicator:  goi.FocusNone,
			KeyboardFocus:   goi.FocusNone,
			HoverBackground: goi.Solid(surface),
			RowHeight:       float32(GridRowHeight),
		},
		Layout: layout,
	})
	u.Theme.Surface = surface
	return result
}
