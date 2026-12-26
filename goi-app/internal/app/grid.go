package app

import (
	"slices"
	"strconv"

	"github.com/loissascha/goi"
)

func gridLabelStyle(windowHeight, fontSize, lineHeight float32, maxLines int) goi.LabelStyle {
	// Reduce labels by up to 2 dp at 540 dp, keeping desktop sizes at 900 dp.
	reduction := max(0, min(2, (900-windowHeight)/180))
	return goi.LabelStyle{
		FontSize: fontSize - reduction,
		Height:   lineHeight - 1.5*reduction,
		Align:    goi.AlignCenter,
		Wrap:     true,
		MaxLines: maxLines,
		Ellipsis: maxLines > 0,
	}
}

func gridMinCellWidth(width, height float32) float32 {
	if width < 450 {
		return 150
	}
	// Use the full window height so every grid on Home has the same columns.
	// A 960x540 dp TV fits six cells, including page padding and a scrollbar.
	return max(150, min(250, height*0.275))
}

// GOI reveals an entire grid when the remote enters it. On the scrolling
// Home page, give each row its own target so the first row stays in view.
func drawHomeGrid(u *goi.UI, id string, items []goi.CollectionItem, selection *goi.Selection, layout func(*goi.UI, goi.CollectionCell)) goi.CollectionResult {
	cols := max(1, int(u.AvailableWidth()/gridMinCellWidth(u.Width, u.Height)))
	var result goi.CollectionResult
	for start := 0; start < len(items); start += cols {
		rowID := id + "_" + strconv.Itoa(start/cols)
		row := items[start:min(start+cols, len(items))]
		if u.Focused(rowID) {
			index := slices.IndexFunc(items, func(item goi.CollectionItem) bool {
				return item.ID == selection.Cursor
			})
			if index < start || index >= start+len(row) {
				// Keep the column when moving vertically, clamping the last row.
				column := min(max(index, 0)%cols, len(row)-1)
				selection.Set(row[column].ID)
				u.Focus(rowID)
			}
		}
		r := drawGrid(u, rowID, goi.AutoHeight, row, selection, layout)
		if r.Activated != "" {
			result = r
		}
	}
	return result
}

func drawGrid(u *goi.UI, gridId string, height float32, collection []goi.CollectionItem, selection *goi.Selection, layout func(u *goi.UI, cc goi.CollectionCell)) goi.CollectionResult {
	// Keep the cursor for re-entry, but only paint selection in the active grid.
	focused := u.Focused(gridId)
	visible := *selection
	if !focused {
		visible.IDs = nil
	}
	surface := u.Theme.Surface
	u.Theme.Surface = u.Theme.Background
	result := u.GridView(gridId, collection, &visible, height, goi.CollectionOptions{
		ActivateOnSingleClick: true,
		AutoRowHeight:         true,
		MinCellWidth:          gridMinCellWidth(u.Width, u.Height),
		Style: goi.ListStyle{
			FocusIndicator:  goi.FocusNone,
			KeyboardFocus:   goi.FocusNone,
			HoverBackground: goi.Solid(surface),
		},
		Layout: layout,
	})
	u.Theme.Surface = surface
	if focused || result.Changed {
		*selection = visible
	}
	// D-pad edge moves can transfer focus during GridView's input handling.
	if focused != u.Focused(gridId) {
		u.RequestRedraw()
	}
	return result
}
