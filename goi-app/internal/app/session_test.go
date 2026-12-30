package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/config"
)

func TestStartupSession(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"XDG_CONFIG_HOME", "HOME", "AppData", "APPDATA", "home"} {
		t.Setenv(key, dir)
	}
	var logins atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/login" {
			t.Errorf("unexpected request: %s", r.URL.Path)
		}
		logins.Add(1)
		fmt.Fprint(w, `{"token":"test"}`)
	}))
	defer server.Close()

	c, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(c, goi.NewRouter(PathHome))
	a.update(goi.Waker{})
	if a.router.Path() != PathServerSelection {
		t.Fatal("expected server selection on first launch")
	}
	if err := c.AddServer(t.Context(), server.URL); err != nil {
		t.Fatal(err)
	}
	a.update(goi.Waker{})
	if a.router.Path() != PathProfileSelection || a.lclient == nil || a.lclient.OnLibraryChanged == nil {
		t.Fatal("profile selection needs a client in the same frame")
	}
	if err := c.SetActiveProfile(t.Context(), "alice"); err != nil {
		t.Fatal(err)
	}
	a.update(goi.Waker{})
	if a.router.Path() != PathHome || !a.lclient.LoggedIn() {
		t.Fatal("expected login before drawing home")
	}

	a = NewApp(c, goi.NewRouter(PathHome))
	a.update(goi.Waker{})
	if a.lclient == nil || !a.lclient.LoggedIn() || a.router.Path() != PathHome {
		t.Fatal("saved profile was not restored on startup")
	}
	a.update(goi.Waker{})
	if logins.Load() != 2 {
		t.Fatalf("expected one login per session, got %d", logins.Load())
	}
	if err := c.SetActiveProfile(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	a.update(goi.Waker{})
	if a.router.Path() != PathProfileSelection || a.lclient == nil || a.lclient.LoggedIn() {
		t.Fatal("changing profiles should clear the previous session")
	}
}
