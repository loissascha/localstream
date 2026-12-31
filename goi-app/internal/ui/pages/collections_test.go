//go:build !sdl3

package pages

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
	"github.com/loissascha/localstream/goi-app/internal/ui"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func TestCollectionDetailsScrollBelowMenu(t *testing.T) {
	state := &collectionsState{ready: make(chan struct{}), name: "Test collection"}
	for i := range 120 {
		item := goi.CollectionItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Title %d", i)}
		state.shows.items = append(state.shows.items, item)
		state.movies.items = append(state.movies.items, item)
	}
	close(state.ready)
	page := &Collections{
		AppContext: &app.AppContext{LClient: localstream.NewLocalstream("")},
		ID:         "test", state: state,
	}
	var menu goi.Rect
	window, draw := tvWindow(t, func(u *goi.UI) {
		u.Button("menu", "Collections")
		menu = u.State("menu").Visible
		page.Run(u)
	})
	draw()
	draw()
	initial := menu
	window.Move(480, 300)
	window.Scroll(0, 240)
	draw()
	draw()
	if state.detailsScroll <= 0 || menu != initial || menu.H == 0 {
		t.Fatalf("scroll offset %v, menu moved from %v to %v", state.detailsScroll, initial, menu)
	}
}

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
	router := goi.NewRouter(path.Collections)
	ctx := &app.AppContext{App: collectionNav{router: router}, LClient: localstream.NewLocalstream(server.URL), ImageCache: cache.NewImageCache(0, goi.Waker{})}
	window, draw := tvWindow(t, func(u *goi.UI) {
		page, _ := router.State().(*Collections)
		if page == nil {
			p, _ := router.Match(path.Collections + "/:id")
			page = &Collections{AppContext: ctx, ID: p["id"]}
			router.SetState(page)
		}
		page.Run(u)
	})
	load := func() *collectionsState {
		t.Helper()
		draw()
		state := router.State().(*Collections).state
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
	if router.Path() != "/collections/a" {
		t.Fatalf("expected alphabetically first collection, got %s", router.Path())
	}
	details := load()
	press(goi.KeyTab)
	press(goi.KeyEnter)
	if router.Path() != "/shows/s1" || !router.Back() || router.State().(*Collections).state != details {
		t.Fatal("expected earliest show and return to the same collection")
	}
	draw()
	press(goi.KeyTab)
	press(goi.KeyEnter)
	if router.Path() != "/movies/m1" || !router.Back() || !router.Back() || router.State().(*Collections).state != list {
		t.Fatal("expected earliest movie and return through details to the list")
	}
	draw()
	if requests.Load() != 2 {
		t.Fatalf("expected one request per page, got %d", requests.Load())
	}
}

type collectionNav struct {
	ui.App
	router *goi.Router
}

func (n collectionNav) SwitchPage(target string) error { n.router.Push(target); return nil }
