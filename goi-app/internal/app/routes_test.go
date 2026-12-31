//go:build !sdl3

package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui/pages"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func TestRouteAccessAndDynamicIDs(t *testing.T) {
	c := testConfig(t)
	a := NewApp(c, goi.NewRouter("/shows/watch/episode"))
	updateSession(t, a)
	if a.router.Path() != path.ServerSelection {
		t.Fatal("unauthenticated watch route bypassed server selection")
	}
	if err := a.SwitchPage("/movies/watch/invalid/extra"); err == nil || a.router.Path() != path.ServerSelection {
		t.Fatal("invalid route changed history")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "denied", http.StatusUnauthorized)
	}))
	defer server.Close()
	if err := c.AddServer(t.Context(), server.URL); err != nil {
		t.Fatal(err)
	}
	if err := a.SwitchPage("/movies/42"); err != nil {
		t.Fatal(err)
	}
	updateSession(t, a)
	if a.router.Path() != path.ProfileSelection {
		t.Fatal("movie route bypassed profile selection")
	}
	if err := c.SetActiveProfile(t.Context(), "alice"); err != nil {
		t.Fatal(err)
	}
	if err := a.SwitchPage("/movies/42"); err != nil {
		t.Fatal(err)
	}
	a.update(goi.Waker{})
	if a.active != nil || a.session.pending == nil {
		t.Fatal("protected page active during login")
	}
	updateSession(t, a)
	if a.session.err == nil || a.active != nil {
		t.Fatal("protected page active after failed login")
	}
	for _, base := range []string{path.Movies, path.Shows, path.Collections, path.Movies + "/watch", path.Shows + "/watch"} {
		if err := a.SwitchPage(path.WithID(base, "a/b ?")); err != nil {
			t.Fatal(err)
		}
		r, id := a.resolve(a.router)
		if r == nil || r.access != requiresLogin || id != "a/b ?" {
			t.Fatalf("incorrect route for %s: %v, %q", base, r, id)
		}
	}
}

func TestProfileSelectionAndRetry(t *testing.T) {
	c := testConfig(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/users/list":
			fmt.Fprint(w, `[{"id":42,"username":"alice"}]`)
		case "/api/auth/login":
			http.Error(w, "denied", http.StatusUnauthorized)
		default:
			t.Errorf("unexpected protected request: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	if err := c.AddServer(t.Context(), server.URL); err != nil {
		t.Fatal(err)
	}
	a := NewApp(c, goi.NewRouter(path.Home))
	a.apx.ImageCache = cache.NewImageCache(0, goi.Waker{})
	window, draw := tvWindow(t, a.Run)
	click := func(id string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for {
			draw()
			if err := window.Click(id); err == nil {
				draw()
				return
			} else if time.Now().After(deadline) {
				t.Fatal(err)
			}
			time.Sleep(time.Millisecond)
		}
	}
	click("profile_42")
	click("retry-login")
	click("change-profile")
	click("change_server")
	draw()
	if a.router.Path() != path.ServerSelection || a.apx.LClient != nil || c.ActiveProfile() != "" {
		t.Fatal("expected a cleared session after changing servers")
	}
}

func TestHomeRefreshAndNavigation(t *testing.T) {
	latest := make(chan string, 16)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/login":
			fmt.Fprint(w, `{"token":"test"}`)
		case "/api/watchstate/latest/shows", "/api/v1/watchstate/movie/latest":
			latest <- r.URL.Path
			fmt.Fprint(w, `{"watchstates":[]}`)
		default:
			fmt.Fprint(w, `{}`)
		}
	}))
	defer server.Close()
	c := testConfig(t)
	if err := c.AddServer(t.Context(), server.URL); err != nil {
		t.Fatal(err)
	}
	if err := c.SetActiveProfile(t.Context(), "alice"); err != nil {
		t.Fatal(err)
	}
	a := NewApp(c, goi.NewRouter(path.Home))
	a.apx.ImageCache = cache.NewImageCache(0, goi.Waker{})
	window, draw := tvWindow(t, a.Run)
	checkHome := func() {
		t.Helper()
		if a.router.Path() != path.Home || a.active == nil {
			t.Fatal("expected Home")
		}
		for _, want := range []string{"/api/watchstate/latest/shows", "/api/v1/watchstate/movie/latest"} {
			select {
			case got := <-latest:
				if got != want {
					t.Fatalf("got %s, expected %s", got, want)
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("missing watchstate refresh: %s", want)
			}
		}
		draw()
		draw()
	}
	updateSession(t, a)
	checkHome()
	click := func(id string) {
		t.Helper()
		if err := window.Click(id); err != nil {
			t.Fatal(err)
		}
		draw()
		draw()
	}
	click("nav-Movies")
	if a.router.Path() != path.Movies {
		t.Fatal("Movies button did not switch pages")
	}
	if err := a.SwitchPage("/movies/film"); err != nil {
		t.Fatal(err)
	}
	draw()
	if movie, ok := a.active.page.(*pages.MovieDetails); !ok || movie.ID != "film" {
		t.Fatal("wrong movie page")
	}
	click("nav-Movies")
	if a.router.Path() != path.Movies {
		t.Fatal("Movies button did not exit details")
	}
	click("nav-Home")
	checkHome()
	home := a.active
	a.PlayEpisode(&localstream.ShowInfo{}, localstream.SeasonInfo{}, &localstream.EpisodeInfo{ID: "ep"})
	a.update(goi.Waker{})
	if a.active.layout != fullscreen || a.playback == nil {
		t.Fatal("player did not open")
	}
	a.back()
	draw()
	if a.playback != nil || a.active != home {
		t.Fatal("Back did not close player and restore Home")
	}
	checkHome()
	click("nav-Shows")
	if !a.router.Back() {
		t.Fatal("missing Home history")
	}
	draw()
	checkHome()
	if !a.router.Forward() {
		t.Fatal("missing Shows history")
	}
	draw()
	if a.router.Path() != path.Shows {
		t.Fatal("Forward did not restore Shows")
	}
	client := a.apx.LClient
	if err := c.SetActiveProfile(t.Context(), "bob"); err != nil {
		t.Fatal(err)
	}
	updateSession(t, a)
	if !a.router.Back() {
		t.Fatal("missing previous visit")
	}
	draw()
	if a.active == home || a.apx.LClient == client {
		t.Fatal("new profile reused old page or session")
	}
	checkHome()
}
