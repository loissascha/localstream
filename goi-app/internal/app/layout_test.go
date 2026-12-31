//go:build !sdl3

package app

import (
	"fmt"
	"testing"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/icons"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func TestMenuFocusAcrossVisits(t *testing.T) {
	router := goi.NewRouter(path.Home)
	a := NewApp(nil, router)
	var focused string
	window, err := goi.NewHeadless(goi.HeadlessOptions{
		Width: 960, Height: 540, Router: router,
	}, func(u *goi.UI) {
		a.drawNavigation(u, compact)
		u.Button("content", "Content")
		focused = ""
		for _, id := range []string{"nav-Home", "nav-Shows", "nav-Movies", "nav-Collections", "content"} {
			if u.Focused(id) {
				focused = id
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	draw := func() {
		t.Helper()
		if _, err := window.Draw(); err != nil {
			t.Fatal(err)
		}
	}
	press := func(key rune) {
		t.Helper()
		window.Press(key, 0)
		draw()
		draw()
	}
	draw()
	press(goi.KeyTab)
	press(goi.KeyTab)
	press(goi.KeyEnter)
	if router.Path() != path.Shows || focused != "nav-Shows" {
		t.Fatalf("opening Shows: path %q, focus %q", router.Path(), focused)
	}
	press(goi.KeyTab)
	if focused != "nav-Movies" {
		t.Fatalf("expected focus to move to Movies, got %q", focused)
	}
	press(goi.KeyEnter)
	if router.Path() != path.Movies || focused != "nav-Movies" {
		t.Fatalf("opening Movies: path %q, focus %q", router.Path(), focused)
	}
	press(goi.KeyTab)
	press(goi.KeyTab)
	if focused != "content" {
		t.Fatalf("menu stole focus from content: %q", focused)
	}
	if !router.Back() {
		t.Fatal("expected Shows in history")
	}
	draw()
	if router.Path() != path.Shows || focused != "nav-Movies" {
		t.Fatalf("Back should restore the last focused button on Shows, got %q", focused)
	}
}

func TestResponsiveNavigation(t *testing.T) {
	for _, size := range []struct {
		width, height int
		scale         float32
		bottom        bool
	}{
		{320, 568, 1, true},
		{390, 844, 2, true},
		{599, 400, 1, true},
		{600, 800, 1, false},
		{844, 390, 1, false},
		{960, 540, 1, false},
		{1000, 720, 1, false},
		{1920, 1080, 1, false},
	} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			a := NewApp(testConfig(t), goi.NewRouter("/movies/film"))
			a.active = &visit{}
			a.router.SetState(a.active)
			theme := Theme()
			states := map[string]goi.WidgetState{}
			window, err := goi.NewHeadless(goi.HeadlessOptions{
				Width: size.width, Height: size.height, Scale: size.scale, Theme: &theme,
			}, func(u *goi.UI) {
				a.drawLayout(u, mainLayout, func(u *goi.UI) {
					u.Button("content", "Content", goi.ButtonStyle{Height: u.AvailableHeight()})
				})
				for _, id := range []string{"settings", "nav-Home", "nav-Shows", "nav-Movies", "nav-Collections", "content"} {
					states[id] = u.State(id)
				}
				if a.apx.Icon(u, icons.Settings, 24) == nil {
					t.Fatal("missing cog icon")
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			defer window.Close()
			draw := func() {
				t.Helper()
				if _, err := window.Draw(); err != nil {
					t.Fatal(err)
				}
			}
			draw()
			draw()
			for id, s := range states {
				if s.Bounds.W < 48 || s.Bounds.H < 48 || s.Visible != s.Bounds {
					t.Errorf("%s is clipped or too small: bounds %v visible %v", id, s.Bounds, s.Visible)
				}
			}
			body := states["content"].Bounds
			nav := states["nav-Movies"].Bounds
			if size.bottom {
				if nav.Y < body.Y+body.H || nav.Y+nav.H < float32(size.height)-16 {
					t.Fatalf("bottom bar %v overlaps content %v or floats above bottom", nav, body)
				}
			} else if nav.Y+nav.H > body.Y {
				t.Fatalf("top navigation %v overlaps content %v", nav, body)
			}
			if err := window.Click("settings"); err != nil {
				t.Fatal(err)
			}
			draw()
			if !a.settingsOpen {
				t.Fatal("settings did not open")
			}
			window.Press(goi.KeyEscape, 0)
			draw()
			if a.settingsOpen {
				t.Fatal("settings did not close")
			}
			if err := window.Click("nav-Movies"); err != nil {
				t.Fatal(err)
			}
			draw()
			if a.router.Path() != path.Movies {
				t.Fatal("navigation from details failed")
			}
			if err := window.Click("settings"); err != nil {
				t.Fatal(err)
			}
			draw()
			if err := window.Click("change-profile", "settings"); err != nil {
				t.Fatal(err)
			}
			draw()
			if a.settingsOpen || a.router.Path() != path.ProfileSelection {
				t.Fatal("change profile did not navigate and close settings")
			}
		})
	}
}
