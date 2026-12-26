package app

import "github.com/loissascha/goi"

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

func drawHomeGrid(u *goi.UI, id string, items []goi.CollectionItem, selection *goi.Selection, layout func(*goi.UI, goi.CollectionCell)) goi.CollectionResult {
	return drawGrid(u, id, goi.AutoHeight, items, selection, layout)
}

func drawGrid(u *goi.UI, gridId string, height float32, collection []goi.CollectionItem, selection *goi.Selection, layout func(u *goi.UI, cc goi.CollectionCell)) goi.CollectionResult {
	// Keep the cursor for re-entry, but only paint selection in the active grid.
	focused := u.Focused(gridId)
	visible := *selection
	if !focused {
		visible.IDs = nil
	} else if visible.Cursor == "" && len(collection) > 0 {
		// GOI initializes the cursor on entry but leaves selection unchanged.
		// Highlight the first card on the same frame.
		visible.Set(collection[0].ID)
	} else if visible.Cursor != "" && !visible.Contains(visible.Cursor) {
		visible.Set(visible.Cursor)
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
