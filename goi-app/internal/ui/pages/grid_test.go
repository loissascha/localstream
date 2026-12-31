//go:build !sdl3

package pages

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
)

func tvWindow(t *testing.T, draw func(*goi.UI)) (*goi.Headless, func()) {
	t.Helper()
	theme := goi.Dark()
	theme.Padding = 0
	window, err := goi.NewHeadless(goi.HeadlessOptions{Width: 960, Height: 540, Theme: &theme}, draw)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(window.Close)
	return window, func() {
		t.Helper()
		if _, err := window.Draw(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPosterGridPrefetch(t *testing.T) {
	a := &app.AppContext{ImageCache: cache.NewImageCache(0, goi.Waker{})}
	grid := &posterGrid{}
	window, draw := tvWindow(t, func(u *goi.UI) {
		u.Panel(goi.PanelStyle{Padding: 16}, func(u *goi.UI) {
			u.Button("tabs", "Movies")
			u.Space(50) // Leave room for one complete row and part of the second.
			drawPosterGrid(a, u, "movies", grid, 32, 1, func(i int) poster {
				// Supply the catalog in reverse order with mixed-case titles.
				n := 31 - i
				id := strconv.Itoa(n)
				title := fmt.Sprintf("%s %02d", []string{"Film", "film"}[n%2], n)
				return poster{id: id, title: title, url: id}
			})
		})
	})
	draw()
	draw()
	draw()
	if grid.items[0].ID != "0" || grid.items[1].ID != "1" || grid.items[31].ID != "31" {
		t.Fatalf("expected case-insensitive title order, got %v", grid.items)
	}
	if len(grid.nearby) != 6 || grid.nearby[0] != "12" || grid.nearby[5] != "17" {
		t.Fatalf("expected only the third row, got %v", grid.nearby)
	}
	window.Press(goi.KeyTab, 0)
	draw()
	window.Press(goi.KeyTab, 0)
	draw()
	for range 3 {
		window.Press(goi.KeyDown, 0)
		draw()
		draw()
	}
	if len(grid.nearby) != 12 || grid.nearby[0] != "6" || grid.nearby[6] != "24" {
		t.Fatalf("expected rows above and below, got %v", grid.nearby)
	}
	window.Press(goi.KeyEnd, 0)
	draw()
	draw()
	if len(grid.nearby) != 6 || grid.nearby[0] != "18" {
		t.Fatalf("expected only the row above the last two rows, got %v", grid.nearby)
	}
}
