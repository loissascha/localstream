package localstream

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Localstream {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewLocalstream(server.URL)
}

func TestRegisterAndCheckAdmin(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /api/auth/register":
			var body LoginRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username != "alex" {
				t.Errorf("registration: %+v, %v", body, err)
			}
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"token":"abc"}`)
		case "GET /api/auth/user/admin":
			if got := r.Header.Get("Authorization"); got != "Bearer abc" {
				t.Errorf("Authorization: %q", got)
			}
			fmt.Fprint(w, `{"id":42,"is_admin":true}`)
		default:
			http.NotFound(w, r)
		}
	})
	c.cachedProfiles = []ProfileResponse{{Username: "old"}}
	if err := c.Register("alex"); err != nil {
		t.Fatal(err)
	}
	if !c.LoggedIn() || c.cachedProfiles != nil {
		t.Fatal("expected a signed-in user and refreshed profile cache on next access")
	}
	admin, err := c.IsAdmin()
	if err != nil || !admin.IsAdmin || admin.ID != 42 {
		t.Fatalf("admin: %+v, %v", admin, err)
	}
}

func TestEpisodeSubtitles(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /api/v1/show/subtitles/search":
			q := r.URL.Query()
			if q.Get("show") != "A & B+" || q.Get("season") != "2" || q.Get("episode") != "3" || q.Get("lang") != "en" {
				t.Errorf("search parameters: %v", q)
			}
			fmt.Fprint(w, `[{"name":"English","lang_short":"en","url":"/file"}]`)
		case "POST /api/v1/show/subtitles/e1/create":
			if r.Header.Get("Content-Type") != "application/json" {
				t.Error("expected JSON request")
			}
			var body SubtitleProviderResult
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Url != "/file" || body.LangShort != "en" {
				t.Errorf("subtitle: %+v, %v", body, err)
			}
			fmt.Fprint(w, `true`)
		default:
			http.NotFound(w, r)
		}
	})
	results, err := c.SearchEpisodeSubtitles("A & B+", 2, 3, "en")
	if err != nil || len(results) != 1 {
		t.Fatalf("results: %+v, %v", results, err)
	}
	if err := c.CreateEpisodeSubtitle("e1", results[0]); err != nil {
		t.Fatal(err)
	}
}

func TestLatestShowWatchstates(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/watchstate/latest/shows" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"watchstates":[{"episode_id":"e1","position":12.5,
			"show_info":{"medium_image_url":"/poster"},
			"episode_info":{"original_image_url":"https://example.org/still"}}]}`)
	})
	result, err := c.LatestShowWatchstates()
	if err != nil || len(result.Watchstates) != 1 {
		t.Fatalf("watchstates: %+v, %v", result, err)
	}
	state := result.Watchstates[0]
	if state.Position != 12.5 || state.EpisodeID != "e1" || state.ShowInfo.MediumImageUrl != c.baseAddress+"/poster" ||
		state.EpisodeInfo.OriginalImageUrl != "https://example.org/still" {
		t.Fatalf("unexpected state: %+v", state)
	}
}

func TestLibraryResponses(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "DELETE /api/admin/libraries/abc":
			w.WriteHeader(http.StatusOK)
		case "GET /api/libraries":
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		default:
			http.NotFound(w, r)
		}
	})
	if err := c.DeleteLibrary("abc"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Libraries(); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected 401, got %v", err)
	}
}

func TestPlaybackUrls(t *testing.T) {
	c := NewLocalstream("https://example.org")
	c.token = "a+b&c"
	for path, raw := range map[string]string{
		"/api/episodes/stream":            c.GetEpisodePlaybackUrl("id+1"),
		"/api/movies/stream":              c.GetMoviePlaybackUrl("id+1"),
		"/api/movies/s1/transcode/stream": c.GetTranscodedMoviePlaybackUrl("s1"),
	} {
		u, err := url.Parse(raw)
		if err != nil || u.Path != path || u.Query().Get("token") != c.token {
			t.Errorf("unexpected playback URL: %s", raw)
		} else if !strings.Contains(path, "transcode") && u.Query().Get("id") != "id+1" {
			t.Errorf("incorrect media id: %s", raw)
		}
	}
}
