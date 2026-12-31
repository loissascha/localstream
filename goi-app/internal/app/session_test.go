package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func testConfig(t *testing.T) *config.Config {
	t.Helper()
	dir := t.TempDir()
	for _, key := range []string{"XDG_CONFIG_HOME", "HOME", "AppData", "APPDATA", "home"} {
		t.Setenv(key, dir)
	}
	c, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestStartupSession(t *testing.T) {
	c := testConfig(t)
	var logins atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/watchstate/latest/shows" || r.URL.Path == "/api/v1/watchstate/movie/latest" {
			fmt.Fprint(w, `{}`)
			return
		}
		if r.URL.Path != "/api/auth/login" {
			t.Errorf("unexpected request: %s", r.URL.Path)
		}
		logins.Add(1)
		fmt.Fprint(w, `{"token":"test"}`)
	}))
	defer server.Close()

	a := NewApp(c, goi.NewRouter(path.Home))
	updateSession(t, a)
	if a.router.Path() != path.ServerSelection {
		t.Fatal("expected server selection on first launch")
	}
	if err := c.AddServer(t.Context(), server.URL); err != nil {
		t.Fatal(err)
	}
	updateSession(t, a)
	if a.router.Path() != path.ProfileSelection || a.apx.LClient == nil || a.apx.LClient.OnLibraryChanged == nil {
		t.Fatal("profile selection needs a client in the same frame")
	}
	if err := c.SetActiveProfile(t.Context(), "alice"); err != nil {
		t.Fatal(err)
	}
	updateSession(t, a)
	if a.router.Path() != path.Home || !a.apx.LClient.LoggedIn() {
		t.Fatal("expected login before drawing home")
	}

	a = NewApp(c, goi.NewRouter(path.Home))
	updateSession(t, a)
	if a.apx.LClient == nil || !a.apx.LClient.LoggedIn() || a.router.Path() != path.Home {
		t.Fatal("saved profile was not restored on startup")
	}
	updateSession(t, a)
	if logins.Load() != 2 {
		t.Fatalf("expected one login per session, got %d", logins.Load())
	}
	if err := c.SetActiveProfile(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	updateSession(t, a)
	if a.router.Path() != path.ProfileSelection || a.apx.LClient == nil || a.apx.LClient.LoggedIn() {
		t.Fatal("changing profiles should clear the previous session")
	}
}

func updateSession(t *testing.T, a *App) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		a.update(goi.Waker{})
		if a.session.pending == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("login timed out")
		}
		time.Sleep(time.Millisecond)
	}
}
