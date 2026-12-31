package pages

import (
	"image"
	"math"
	"slices"
	"strings"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
)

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
func drawPosterGrid(a *app.AppContext, u *goi.UI, id string, grid *posterGrid, count int, revision uint64, at func(int) poster) string {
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
	result := ui.DrawGrid(u, id, u.AvailableHeight(), grid.items, &grid.selection, func(u *goi.UI, cell goi.CollectionCell) {
		i := grid.index[cell.Item.ID]
		if columns == 0 {
			posterSize = app.WebImageSize(u.AvailableWidth(), u.Scale(), 2.0/3)
			// GOI gives us the padded content width. Rounding accounts for
			// the scrollbar gutter, even when only a partial last row is visible.
			columns = max(1, int(math.Round(float64(width/(cell.Bounds.W+2*ui.GridCellPadding)))))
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
		ui.DrawPosterCaption(u, p.title, p.year)
	})

	grid.nearby = grid.nearby[:0]
	for i := max(0, first-columns); i < first; i++ {
		grid.nearby = append(grid.nearby, at(grid.order[i]).url)
	}
	for i := end; i < min(count, end+columns); i++ {
		grid.nearby = append(grid.nearby, at(grid.order[i]).url)
	}
	a.ImageCache.Prefetch(grid.nearby, posterSize)
	return result.Activated
}
