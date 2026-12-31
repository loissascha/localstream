package ui

import (
	"strconv"

	"github.com/loissascha/goi"
)

const GridCellPadding = 10

func GridLabelStyle(windowHeight, fontSize, lineHeight float32, maxLines int) goi.LabelStyle {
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

func PosterTitleStyle(u *goi.UI) goi.LabelStyle {
	return GridLabelStyle(u.Height, 15, 20, 2)
}

func PosterDetailStyle(u *goi.UI, lines int) goi.LabelStyle {
	style := GridLabelStyle(u.Height, 13, 18, lines)
	style.Text = u.Theme.Muted
	return style
}

func DrawPosterCaption(u *goi.UI, title string, year int) {
	u.Label(title, PosterTitleStyle(u))
	if year > 0 {
		u.Label(strconv.Itoa(year), PosterDetailStyle(u, 1))
	}
}

func gridMinCellWidth(width, height float32) float32 {
	if width < 450 {
		return 150
	}
	// Use the full window height so all poster rows share the same sizing.
	// A 960x540 dp TV fits six cells, including page padding and a scrollbar.
	return max(150, min(250, height*0.275))
}

func DrawGrid(u *goi.UI, gridId string, height float32, collection []goi.CollectionItem, selection *goi.Selection, layout func(u *goi.UI, cc goi.CollectionCell)) goi.CollectionResult {
	return DrawGridWithReveal(u, gridId, height, collection, selection, "", layout)
}

// DrawGridWithReveal scrolls to revealID. Supply the ID only on the jump frame.
func DrawGridWithReveal(u *goi.UI, gridId string, height float32, collection []goi.CollectionItem, selection *goi.Selection, revealID string, layout func(u *goi.UI, cc goi.CollectionCell)) goi.CollectionResult {
	return drawCards(u, gridId, height, 0, collection, selection, revealID, layout)
}

func DrawHomeRow(u *goi.UI, id, title string, items []goi.CollectionItem, selection *goi.Selection, captionLines int, layout func(*goi.UI, goi.CollectionCell)) goi.CollectionResult {
	if len(items) == 0 {
		return goi.CollectionResult{}
	}
	u.Label(title)
	width := gridMinCellWidth(u.Width, u.Height)
	posterHeight := (width - 2*GridCellPadding) * 1.5
	const progress, gap = 6, 3
	name := PosterTitleStyle(u)
	detail := PosterDetailStyle(u, captionLines-name.MaxLines)
	height := posterHeight + 2*GridCellPadding + float32(name.MaxLines)*name.Height + float32(detail.MaxLines)*detail.Height + progress + 3*gap
	return drawCards(u, id, height, width, items, selection, "", func(u *goi.UI, cell goi.CollectionCell) {
		u.Theme.Gap = gap
		layout(u, cell)
	})
}

func drawCards(u *goi.UI, gridId string, height, rowCellWidth float32, collection []goi.CollectionItem, selection *goi.Selection, revealID string, layout func(*goi.UI, goi.CollectionCell)) goi.CollectionResult {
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
	options := goi.CollectionOptions{
		Reveal:                revealID,
		ActivateOnSingleClick: true,
		Style: goi.ListStyle{
			Padding:         GridCellPadding,
			FocusIndicator:  goi.FocusNone,
			KeyboardFocus:   goi.FocusNone,
			HoverBackground: goi.Solid(surface),
		},
		Layout: func(u *goi.UI, cell goi.CollectionCell) {
			// GOI applies the cell padding horizontally only.
			u.Space(GridCellPadding)
			layout(u, cell)
		},
	}
	var result goi.CollectionResult
	if rowCellWidth > 0 {
		options.CellWidth = rowCellWidth
		options.HideScrollbar = true
		options.Arrows = &goi.ScrollArrows{OnHover: true}
		result = u.HorizontalCollection(gridId, collection, &visible, height, options)
	} else {
		options.AutoRowHeight = true
		options.MinCellWidth = gridMinCellWidth(u.Width, u.Height)
		result = u.GridView(gridId, collection, &visible, height, options)
	}
	u.Theme.Surface = surface
	if focused || result.Changed {
		*selection = visible
	}
	// D-pad edge moves can transfer focus during collection input handling.
	if focused != u.Focused(gridId) {
		u.RequestRedraw()
	}
	return result
}
