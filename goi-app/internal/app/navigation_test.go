//go:build !sdl3

package app

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"testing"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
	"github.com/loissascha/localstream/goi-app/internal/cache"
)

func tvWindow(t *testing.T, draw func(*goi.UI)) (*goi.Headless, func()) {
	t.Helper()
	theme := Theme()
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

func TestGridLabelSizing(t *testing.T) {
	for _, tc := range []struct{ height, size, line float32 }{
		{360, 14, 19}, {540, 14, 19}, {720, 15, 20.5}, {1080, 16, 22},
	} {
		label := gridLabelStyle(tc.height, 16, 22, 2)
		title := gridLabelStyle(tc.height, 18, 26, 2)
		if label.FontSize != tc.size || label.Height != tc.line || title.FontSize != tc.size+2 {
			t.Errorf("height %v: label %v/%v, title %v", tc.height, label.FontSize, label.Height, title.FontSize)
		}
	}
}

func TestWebImageSize(t *testing.T) {
	for _, tc := range []struct {
		width, scale, ratio float32
		want                image.Point
	}{
		{67.5, 2, 2.0 / 3, image.Pt(144, 216)},
		{135, 2, 2.0 / 3, image.Pt(288, 432)},
		{144, 2, 2.0 / 3, image.Pt(288, 432)},
		{144.1, 2, 1.5, image.Pt(336, 224)},
	} {
		if got := webImageSize(tc.width, tc.scale, tc.ratio); got != tc.want {
			t.Errorf("size for %+v: got %v", tc, got)
		}
	}
}

func TestPosterGridPrefetch(t *testing.T) {
	a := &App{imageCache: cache.NewImageCache(0, goi.Waker{})}
	grid := &a.movieGrid
	window, draw := tvWindow(t, func(u *goi.UI) {
		Padding(u, 16, func(u *goi.UI) {
			u.Button("tabs", "Movies")
			u.Space(50) // Leave room for one complete row and part of the second.
			a.drawPosterGrid(u, "movies", grid, 32, 1, func(i int) poster {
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

func TestAutoHeightGridFocus(t *testing.T) {
	var items []goi.CollectionItem
	for i := range 8 {
		items = append(items, goi.CollectionItem{ID: strconv.Itoa(i)})
	}
	var selected goi.Selection
	var top, secondRow float32
	var tab int
	var activated string
	window, draw := tvWindow(t, func(u *goi.UI) {
		top, secondRow = -1, -1
		Padding(u, 16, func(u *goi.UI) {
			u.Tabs("tabs", []string{"Home", "Shows", "Movies"}, &tab)
			u.Label("Continue Shows")
			result := drawGrid(u, "shows", goi.AutoHeight, items, &selected, func(u *goi.UI, cell goi.CollectionCell) {
				if cell.Item.ID == "0" {
					top = cell.Bounds.Y
				} else if cell.Item.ID == "7" {
					secondRow = cell.Bounds.Y
				}
				u.Space(300)
			})
			activated = result.Activated
			u.Space(600)
		})
	})
	draw()
	draw()
	start := top
	window.Press(goi.KeyTab, 0)
	draw()
	window.Press(goi.KeyTab, 0)
	draw()
	draw()
	if start <= 0 || top != start || selected.Cursor != "0" {
		t.Fatalf("first row moved from %v to %v, cursor %q", start, top, selected.Cursor)
	}
	window.Press(goi.KeyRight, 0)
	draw()
	window.Press(goi.KeyDown, 0)
	draw()
	draw()
	if selected.Cursor != "7" || secondRow <= 0 || secondRow+300 > 540 {
		t.Fatalf("expected visible second column in next row, got %q at %v", selected.Cursor, secondRow)
	}
	window.Press(goi.KeyTab, goi.ModShift)
	draw()
	draw()
	if top < 0 {
		t.Fatal("Shift+Tab did not return to the tabs")
	}
	window.Press(goi.KeyTab, 0)
	draw()
	draw()
	if selected.Cursor != "7" || secondRow <= 0 || secondRow+300 > 540 {
		t.Fatalf("re-entry lost the active card: %q at %v", selected.Cursor, secondRow)
	}
	window.Press(goi.KeyEnter, 0)
	draw()
	if activated != "7" {
		t.Fatalf("activated %q", activated)
	}
}

func TestHomeRowScroll(t *testing.T) {
	var items []goi.CollectionItem
	for i := range 10 {
		items = append(items, goi.CollectionItem{ID: strconv.Itoa(i)})
	}
	var selected goi.Selection
	var first, last bool
	var activated string
	window, draw := tvWindow(t, func(u *goi.UI) {
		first, last = false, false
		result := drawHomeRow(u, "recent", "Recent Movies", items, &selected, 2, func(u *goi.UI, cell goi.CollectionCell) {
			first = first || cell.Item.ID == "0"
			last = last || cell.Item.ID == "9"
		})
		activated = result.Activated
	})
	draw()
	if !first || last {
		t.Fatal("expected only the start of the row to be laid out")
	}
	window.Press(goi.KeyTab, 0)
	draw()
	for range 9 {
		window.Press(goi.KeyRight, 0)
		draw()
	}
	draw()
	if first || !last || selected.Cursor != "9" {
		t.Fatalf("expected the last poster to scroll into view, cursor %q", selected.Cursor)
	}
	window.Press(goi.KeyEnter, 0)
	draw()
	if activated != "9" {
		t.Fatalf("activated %q", activated)
	}
}

func TestHomeHighlightFollowsFocus(t *testing.T) {
	var shows, movies goi.Selection
	var highlighted []string
	window, draw := tvWindow(t, func(u *goi.UI) {
		highlighted = nil
		u.Button("tabs", "Home")
		cell := func(u *goi.UI, c goi.CollectionCell) {
			if c.Selected {
				highlighted = append(highlighted, c.Item.ID)
			}
			u.Space(60)
		}
		drawHomeRow(u, "shows", "Shows", []goi.CollectionItem{{ID: "a"}, {ID: "b"}}, &shows, 2, cell)
		drawHomeRow(u, "movies", "Movies", []goi.CollectionItem{{ID: "c"}}, &movies, 2, cell)
		u.Button("end", "End")
	})
	check := func(want string) {
		t.Helper()
		draw()
		if want == "" && len(highlighted) == 0 {
			return
		}
		if len(highlighted) != 1 || highlighted[0] != want {
			t.Fatalf("highlighted %v, want %q", highlighted, want)
		}
	}
	check("")
	window.Press(goi.KeyTab, 0)
	check("")
	window.Press(goi.KeyTab, 0)
	check("a")
	window.Press(goi.KeyRight, 0)
	check("b")
	window.Press(goi.KeyTab, 0)
	check("c")
	window.Press(goi.KeyTab, 0)
	check("")
	window.Press(goi.KeyTab, goi.ModShift)
	check("c")
	window.Press(goi.KeyTab, goi.ModShift)
	check("b")
}

func TestNextEpisodeOverlay(t *testing.T) {
	a := &App{router: goi.NewRouter("/shows/watch/test")}
	player := &video.Player{}
	state := video.State{Ready: true, Playing: true}
	overlay := &videoOverlayState{}
	a.router.SetState(overlay)
	var clicked bool
	window, draw := tvWindow(t, func(u *goi.UI) {
		if overlay.hideAt.IsZero() {
			overlay.activity = u.InputActivity()
			overlay.hideAt = u.Now().Add(-time.Second)
		}
		clicked = a.drawVideoOverlay(u, player, state, "Test", true, func() {}, func() {})
	})
	draw()
	if window.Click("play") == nil {
		t.Fatal("transport controls should be hidden")
	}
	if err := window.Click("nextEpisode"); err != nil {
		t.Fatal(err)
	}
	draw()
	if !clicked {
		t.Fatal("revealing the controls lost the Next Episode click")
	}
}

func TestPlayerTheme(t *testing.T) {
	a := &App{router: goi.NewRouter("/shows/watch/test")}
	player := &video.Player{}
	var play, volume, mute goi.Rect
	window, draw := tvWindow(t, func(u *goi.UI) {
		a.drawVideoOverlay(u, player, player.State(), "Test", false, func() {}, func() {})
		play = u.State("play").Bounds
		volume = u.State("volume").Bounds
		mute = u.State("mute").Bounds
	})
	draw()
	window.Move(mute.X+mute.W/2, mute.Y+mute.H/2)
	frame, err := window.Draw()
	if err != nil {
		t.Fatal(err)
	}
	// Check within each control so the test tolerates layout and font changes.
	check := func(name string, bounds goi.Rect, want goi.Color) {
		t.Helper()
		pixel := color.RGBAModel.Convert(want).(color.RGBA)
		for y := int(bounds.Y); y < int(bounds.Y+bounds.H); y++ {
			for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
				if frame.RGBAAt(x, y) == pixel {
					return
				}
			}
		}
		t.Errorf("%s missing theme color %v in %v", name, want, bounds)
	}
	theme := Theme()
	check("play", play, theme.Accent)
	check("volume track", volume, theme.Muted)
	check("mute hover", mute, theme.Hover)
}

func TestPlayerInitialFocus(t *testing.T) {
	a := &App{router: goi.NewRouter("/shows/watch/test")}
	// A zero player lets the controls render without starting a decoder.
	player := &video.Player{}
	var play, forward bool
	window, draw := tvWindow(t, func(u *goi.UI) {
		a.drawVideoOverlay(u, player, player.State(), "Test", false, func() {}, func() {})
		play, forward = u.Focused("play"), u.Focused("forward")
	})
	draw()
	if !play {
		t.Fatal("Play did not receive initial focus")
	}
	window.Press(goi.KeyTab, 0)
	draw()
	draw()
	if !forward {
		t.Fatal("player did not keep focus on the next control")
	}
}
