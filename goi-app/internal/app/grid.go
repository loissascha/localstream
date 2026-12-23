package app

import "github.com/loissascha/goi"

const (
	ELEMENTS_GRID_MIN_CELL_WIDTH = 250
	ELEMENTS_GRID_ROW_HEIGHT     = 500
)

func drawGrid(u *goi.UI, collection []goi.CollectionItem, selection *goi.Selection, layout func(u *goi.UI, cc goi.CollectionCell)) goi.CollectionResult {
	surface := u.Theme.Surface
	u.Theme.Surface = u.Theme.Background
	result := u.GridView("show_elements_grid", collection, selection, u.AvailableHeight(), goi.CollectionOptions{
		ActivateOnSingleClick: true,
		MinCellWidth:          ELEMENTS_GRID_MIN_CELL_WIDTH,
		Style: goi.ListStyle{
			FocusIndicator:  goi.FocusNone,
			KeyboardFocus:   goi.FocusNone,
			HoverBackground: goi.Solid(surface),
			RowHeight:       ELEMENTS_GRID_ROW_HEIGHT,
		},
		Layout: layout,
	})
	u.Theme.Surface = surface
	return result
}
