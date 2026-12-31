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
	revision       uint64
	items          []goi.CollectionItem
	order          []int // Display position to source index, preserving Home's order.
	index          map[string]int
	selection      goi.Selection
	nearby         []string
	firstByLetter  [26]string
	alphabetScroll float32
	jumpLetter     byte
}

func drawLibrary(a *app.AppContext, u *goi.UI, id string, grid *posterGrid, count int, revision uint64, at func(int) poster) string {
	split := u.Split(goi.Flex(1), goi.Fixed(40))
	activated := drawPosterGrid(a, split[0], id, grid, count, revision, at)
	grid.drawAlphabet(split[1], id)
	return activated
}

func (grid *posterGrid) drawAlphabet(u *goi.UI, gridID string) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	u.ScrollArea("alphabet_scroll", u.AvailableHeight(), &grid.alphabetScroll, func(u *goi.UI) {
		u.Theme.Height = 15
		u.Theme.Gap = 4
		contentHeight := float32(len(alphabet))*(u.Theme.Height+u.Theme.Gap) - u.Theme.Gap
		u.Space(max(0, (u.AvailableHeight()-contentHeight)/2))
		style := u.GhostButton()
		for i := range grid.firstByLetter {
			letter := alphabet[i : i+1]
			if grid.firstByLetter[i] == "" {
				u.Disabled(true, func(u *goi.UI) { u.Button(letter, letter, style) })
			} else if u.Button(letter, letter, style) {
				grid.jumpLetter = alphabet[i]
				u.Focus(gridID)
				u.RequestRedraw()
			}
		}
	}, goi.ScrollbarStyle{Hidden: true})
}

// drawPosterGrid uses the same item source for visible cards and their neighbors.
// Only sort and rebuild the ID lookup when the collection changes.
func drawPosterGrid(a *app.AppContext, u *goi.UI, id string, grid *posterGrid, count int, revision uint64, at func(int) poster) string {
	if grid.revision != revision || len(grid.items) != count {
		grid.items = make([]goi.CollectionItem, count)
		grid.order = make([]int, count)
		grid.index = make(map[string]int, count)
		grid.firstByLetter = [26]string{}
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
			// Reuse the sort keys and record only the first poster per letter.
			if title := titles[source]; len(title) > 0 && title[0] >= 'a' && title[0] <= 'z' {
				letter := title[0] - 'a'
				if grid.firstByLetter[letter] == "" {
					grid.firstByLetter[letter] = p.id
				}
			}
		}
		grid.revision = revision
	}

	width := u.AvailableWidth()
	var posterSize image.Point
	first, end, columns := count, 0, 0
	// Resolve against the latest index in case the catalog changed after the click.
	var reveal string
	if grid.jumpLetter != 0 {
		reveal = grid.firstByLetter[grid.jumpLetter-'A']
		grid.jumpLetter = 0
		if reveal != "" {
			grid.selection.Set(reveal)
		}
	}
	result := ui.DrawGridWithReveal(u, id, u.AvailableHeight(), grid.items, &grid.selection, reveal, func(u *goi.UI, cell goi.CollectionCell) {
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
