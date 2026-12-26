package app

import (
	"math"
	"slices"
	"strings"

	"github.com/loissascha/goi"
)

const gridCellPadding = 10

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
			Padding:         gridCellPadding,
			FocusIndicator:  goi.FocusNone,
			KeyboardFocus:   goi.FocusNone,
			HoverBackground: goi.Solid(surface),
		},
		Layout: func(u *goi.UI, cell goi.CollectionCell) {
			// GOI applies the cell padding horizontally only.
			u.Space(gridCellPadding)
			layout(u, cell)
		},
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

type poster struct {
	id, title, url string
	progress       float32
}

type posterGrid struct {
	revision  uint64
	items     []goi.CollectionItem
	order     []int // Display position to source index, preserving Home's order.
	index     map[string]int
	selection goi.Selection
	nearby    []string
}

// drawPosterGrid uses the same item source for visible cards and their neighbors.
// Only sort and rebuild the ID lookup when the collection changes.
func (a *App) drawPosterGrid(u *goi.UI, id string, grid *posterGrid, count int, revision uint64, at func(int) poster) string {
	if grid.revision != revision || len(grid.items) != count {
		grid.items = make([]goi.CollectionItem, count)
		grid.order = make([]int, count)
		grid.index = make(map[string]int, count)
		titles := make([]string, count)
		for i := range count {
			grid.order[i] = i
			titles[i] = strings.ToLower(at(i).title)
		}
		slices.SortStableFunc(grid.order, func(i, j int) int {
			return strings.Compare(titles[i], titles[j])
		})
		for i, source := range grid.order {
			p := at(source)
			grid.items[i] = goi.CollectionItem{ID: p.id, Label: p.title}
			grid.index[p.id] = i
		}
		grid.revision = revision
	}

	width := u.AvailableWidth()
	first, end, columns := count, 0, 0
	result := drawGrid(u, id, u.AvailableHeight(), grid.items, &grid.selection, func(u *goi.UI, cell goi.CollectionCell) {
		i := grid.index[cell.Item.ID]
		if columns == 0 {
			// GOI gives us the padded content width. Rounding accounts for
			// the scrollbar gutter, even when only a partial last row is visible.
			columns = max(1, int(math.Round(float64(width/(cell.Bounds.W+2*gridCellPadding)))))
		}
		first, end = min(first, i), max(end, i+1)
		p := at(grid.order[i])
		u.Theme.Gap = 0
		if p.url != "" {
			u.ImageRatio(a.imageCache.GetCachedWebImage(p.url), 2.0/3, goi.ImageCover)
		}
		if p.progress > 0 {
			u.Progress(p.progress)
		}
		u.Label(p.title, gridLabelStyle(u.Height, u.Theme.FontSize, 22, 0))
	})

	grid.nearby = grid.nearby[:0]
	for i := max(0, first-columns); i < first; i++ {
		grid.nearby = append(grid.nearby, at(grid.order[i]).url)
	}
	for i := end; i < min(count, end+columns); i++ {
		grid.nearby = append(grid.nearby, at(grid.order[i]).url)
	}
	a.imageCache.Prefetch(grid.nearby)
	return result.Activated
}
