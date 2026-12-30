package app

import (
	"image"
	"math"
	"slices"
	"strconv"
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

func posterTitleStyle(u *goi.UI) goi.LabelStyle {
	return gridLabelStyle(u.Height, 15, 20, 2)
}

func posterDetailStyle(u *goi.UI, lines int) goi.LabelStyle {
	style := gridLabelStyle(u.Height, 13, 18, lines)
	style.Text = u.Theme.Muted
	return style
}

func drawPosterCaption(u *goi.UI, title string, year int) {
	u.Label(title, posterTitleStyle(u))
	if year > 0 {
		u.Label(strconv.Itoa(year), posterDetailStyle(u, 1))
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

func drawGrid(u *goi.UI, gridId string, height float32, collection []goi.CollectionItem, selection *goi.Selection, layout func(u *goi.UI, cc goi.CollectionCell)) goi.CollectionResult {
	return drawCards(u, gridId, height, 0, collection, selection, layout)
}

func drawHomeRow(u *goi.UI, id, title string, items []goi.CollectionItem, selection *goi.Selection, captionLines int, layout func(*goi.UI, goi.CollectionCell)) goi.CollectionResult {
	if len(items) == 0 {
		return goi.CollectionResult{}
	}
	u.Label(title)
	width := gridMinCellWidth(u.Width, u.Height)
	posterHeight := (width - 2*gridCellPadding) * 1.5
	const progress, gap = 6, 3
	name := posterTitleStyle(u)
	detail := posterDetailStyle(u, captionLines-name.MaxLines)
	height := posterHeight + 2*gridCellPadding + float32(name.MaxLines)*name.Height + float32(detail.MaxLines)*detail.Height + progress + 3*gap
	return drawCards(u, id, height, width, items, selection, func(u *goi.UI, cell goi.CollectionCell) {
		u.Theme.Gap = gap
		layout(u, cell)
	})
}

func drawCards(u *goi.UI, gridId string, height, rowCellWidth float32, collection []goi.CollectionItem, selection *goi.Selection, layout func(*goi.UI, goi.CollectionCell)) goi.CollectionResult {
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
		ActivateOnSingleClick: true,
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

type poster struct {
	id, title, url string
	year           int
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
	var posterSize image.Point
	first, end, columns := count, 0, 0
	result := drawGrid(u, id, u.AvailableHeight(), grid.items, &grid.selection, func(u *goi.UI, cell goi.CollectionCell) {
		i := grid.index[cell.Item.ID]
		if columns == 0 {
			posterSize = webImageSize(u.AvailableWidth(), u.Scale(), 2.0/3)
			// GOI gives us the padded content width. Rounding accounts for
			// the scrollbar gutter, even when only a partial last row is visible.
			columns = max(1, int(math.Round(float64(width/(cell.Bounds.W+2*gridCellPadding)))))
		}
		first, end = min(first, i), max(end, i+1)
		p := at(grid.order[i])
		u.Theme.Gap = 0
		if p.url != "" {
			a.DrawWebImage(u, p.url, 2.0/3)
		}
		if p.progress > 0 {
			u.Progress(p.progress)
		}
		drawPosterCaption(u, p.title, p.year)
	})

	grid.nearby = grid.nearby[:0]
	for i := max(0, first-columns); i < first; i++ {
		grid.nearby = append(grid.nearby, at(grid.order[i]).url)
	}
	for i := end; i < min(count, end+columns); i++ {
		grid.nearby = append(grid.nearby, at(grid.order[i]).url)
	}
	a.imageCache.Prefetch(grid.nearby, posterSize)
	return result.Activated
}
