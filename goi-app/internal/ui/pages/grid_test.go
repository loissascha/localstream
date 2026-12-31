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

func TestAlphabetJump(t *testing.T) {
	a := &app.AppContext{ImageCache: cache.NewImageCache(0, goi.Waker{})}
	grid := &posterGrid{}
	source := []poster{
		{id: "z", title: "Zulu"}, {id: "m2", title: "Mars"},
		{id: "m1", title: "magic"}, {id: "empty"}, {id: "number", title: "123"},
	}
	for i := 999; i >= 0; i-- {
		source = append(source, poster{id: strconv.Itoa(i), title: fmt.Sprintf("Alpha %03d", i)})
	}
	revision := uint64(1)
	var focused, disabled bool
	var reads int
	var readFirst, readLast bool
	var activated string
	window, draw := tvWindow(t, func(u *goi.UI) {
		reads = 0
		readFirst, readLast = false, false
		activated = drawLibrary(a, u, "movies_grid", grid, len(source), revision, func(i int) poster {
			reads++
			readFirst = readFirst || source[i].id == "0"
			readLast = readLast || source[i].id == "m1"
			return source[i]
		})
		focused = u.Focused("movies_grid")
		disabled = u.State("B").Disabled
	})
	draw()
	draw()
	if !disabled || grid.firstByLetter['M'-'A'] != "m1" {
		t.Fatal("expected B disabled and lowercase magic before Mars")
	}
	jump := func(letter, want string) {
		t.Helper()
		if err := window.Click(letter); err != nil {
			t.Fatal(err)
		}
		for range 3 {
			draw()
			if reads >= len(source) {
				t.Fatalf("read %d posters for an unchanged catalog", reads)
			}
			if activated != "" {
				t.Fatal("jump opened a poster")
			}
		}
		if !focused || grid.selection.Cursor != want || grid.jumpLetter != 0 {
			t.Fatalf("jump to %s: focus=%v cursor=%q", letter, focused, grid.selection.Cursor)
		}
		if readFirst != (letter == "A") || readLast != (letter != "A") {
			t.Fatalf("grid did not scroll to %s: read first=%v last=%v", letter, readFirst, readLast)
		}
	}
	jump("M", "m1")
	window.Press(goi.KeyRight, 0)
	draw()
	if grid.selection.Cursor != "m2" {
		t.Fatalf("keyboard did not advance from magic to Mars: %q", grid.selection.Cursor)
	}
	jump("A", "0")
	window.Press(goi.KeyEnter, 0)
	draw()
	if activated != "0" {
		t.Fatalf("expected first A poster to activate, got %q", activated)
	}
	source[1].title, source[2].title = "Beta", "Bravo"
	revision++
	draw()
	if disabled || grid.firstByLetter['M'-'A'] != "" {
		t.Fatal("letter index did not refresh on a same-size catalog change")
	}
	jump("B", "m2")
}
