//go:build !sdl3

package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func TestCollectionNavigation(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/api/v1/collections":
			fmt.Fprint(w, `{"collections":[{"id":"z","name":"Zoo"},{"id":"a","name":"action",
				"movies":[{},{"medium_image_url":"/1"},{"medium_image_url":"/2"}],
				"shows":[{"medium_image_url":"/3"},{"medium_image_url":"/4"},{"medium_image_url":"/5"}]}]}`)
		case "/api/v1/collections/a":
			fmt.Fprint(w, `{"collection":{"name":"action"},
				"shows":[{"id":"s2","year":2024,"name":"Alpha"},{"id":"s1","year":2000,"name":"Zulu"}],
				"movies":[{"id":"m2","year":2020,"name":"A"},{"id":"m1","year":2010,"name":"B"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	a := &App{router: goi.NewRouter(path.Collections), lclient: localstream.NewLocalstream(server.URL), imageCache: cache.NewImageCache(0, goi.Waker{})}
	window, draw := tvWindow(t, func(u *goi.UI) {
		p, _ := a.router.Match(path.Collections + "/:id")
		a.drawCollections(u, p["id"])
	})
	load := func() *collectionsState {
		t.Helper()
		draw()
		state := a.router.State().(*collectionsState)
		select {
		case <-state.ready:
		case <-time.After(3 * time.Second):
			t.Fatal("collection request timed out")
		}
		if state.err != nil {
			t.Fatal(state.err)
		}
		draw()
		draw()
		return state
	}
	press := func(key rune) {
		window.Press(key, 0)
		draw()
	}
	list := load()
	if !slices.Equal(list.previews["a"], []string{server.URL + "/1", server.URL + "/2", server.URL + "/3", server.URL + "/4"}) {
		t.Fatalf("unexpected preview %v", list.previews)
	}
	press(goi.KeyTab)
	press(goi.KeyEnter)
	if a.router.Path() != "/collections/a" {
		t.Fatalf("expected alphabetically first collection, got %s", a.router.Path())
	}
	details := load()
	press(goi.KeyTab)
	press(goi.KeyEnter)
	if a.router.Path() != "/shows/s1" || !a.router.Back() || a.router.State() != details {
		t.Fatal("expected earliest show and return to the same collection")
	}
	draw()
	press(goi.KeyTab)
	press(goi.KeyEnter)
	if a.router.Path() != "/movies/m1" || !a.router.Back() || !a.router.Back() || a.router.State() != list {
		t.Fatal("expected earliest movie and return through details to the list")
	}
	draw()
	if requests.Load() != 2 {
		t.Fatalf("expected one request per page, got %d", requests.Load())
	}
}
