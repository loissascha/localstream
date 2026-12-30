package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func TestMoviePlayback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got localstream.SaveMovieWatchstateRequest
		want := localstream.SaveMovieWatchstateRequest{MovieID: "film", Position: 60, Duration: 120}
		if r.Method != "POST" || r.URL.Path != "/api/v1/movie/watchstate" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil || got != want {
			t.Errorf("watchstate: %+v, %v", got, err)
		}
		fmt.Fprint(w, `{"position":60,"duration":120,"percentage":50}`)
	}))
	defer server.Close()
	a := &App{router: goi.NewRouter("/movies/film"), lclient: localstream.NewLocalstream(server.URL)}
	movie := &localstream.MovieInfo{ID: "film", Position: 15, Playable: true}
	a.openMoviePlayer(movie)
	if a.playback == nil || a.router.Path() != "/movies/watch/film" {
		t.Fatal("movie did not open")
	}
	defer a.closePlayer()
	if a.playback.player.State().Position != 15*time.Second {
		t.Error("movie did not resume")
	}
	a.playback.saveProgress(video.State{Position: time.Minute, Duration: 2 * time.Minute})
	if movie.Position != 60 || movie.Percentage != 50 {
		t.Error("movie progress was not updated")
	}
}

func TestNextEpisode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/episodes/next/first":
			fmt.Fprint(w, `{"id":"second","season_id":"s2","number":1,"name":"Return"}`)
		case "/api/v1/seasons/s2":
			fmt.Fprint(w, `{"id":"s2","number":2}`)
		case "/api/episodes/next/second":
			http.NotFound(w, r)
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	a := &App{router: goi.NewRouter(path.Home), lclient: localstream.NewLocalstream(server.URL)}
	a.openEpisodePlayer(&localstream.ShowInfo{Name: "Example"}, localstream.SeasonInfo{ID: "s1"}, &localstream.EpisodeInfo{ID: "first"})
	defer a.closePlayer()
	p := a.playback
	early := video.State{Duration: 20 * time.Minute, Position: 16 * time.Minute}
	late := video.State{Duration: 20 * time.Minute, Position: 17 * time.Minute}
	if p.nextEpisode(early, goi.Waker{}) != nil || p.pending != nil {
		t.Fatal("looked up next episode too early")
	}
	next := p.nextEpisode(late, goi.Waker{})
	if next == nil {
		select {
		case p.next = <-p.pending:
			next = p.nextEpisode(late, goi.Waker{})
		case <-time.After(2 * time.Second):
			t.Fatal("next episode lookup timed out")
		}
	}
	if next == nil || p.nextEpisode(early, goi.Waker{}) != nil || p.nextEpisode(late, goi.Waker{}) != next {
		t.Fatal("seeking should hide and restore the next episode")
	}
	a.openEpisodePlayer(next.show, next.season, &next.episode)
	if a.router.Path() != "/shows/watch/second" || a.playback.title != "Example · S2:E1 Return" {
		t.Fatal("failed to advance into the next season")
	}
	if a.playback.lookupNext() != nil {
		t.Fatal("finale should not offer another episode")
	}
	if !a.router.Back() || a.router.Path() != path.Home {
		t.Fatal("Back should return directly to the original screen")
	}
}

func TestEpisodePlayback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got localstream.SaveEpisodeWatchstateRequest
		want := localstream.SaveEpisodeWatchstateRequest{
			ShowID: "show", SeasonID: "season", EpisodeID: "episode", Position: 30, Duration: 120,
		}
		if r.Method != "POST" || r.URL.Path != "/api/watchstate" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil || got != want {
			t.Errorf("watchstate: %+v, %v", got, err)
		}
		fmt.Fprint(w, `{"position":30,"duration":120,"percentage":25}`)
	}))
	defer server.Close()

	for _, origin := range []string{path.Home, path.Shows + "/show"} {
		t.Run(origin, func(t *testing.T) {
			a := &App{router: goi.NewRouter(origin), lclient: localstream.NewLocalstream(server.URL)}
			show := localstream.ShowInfo{ID: "show", Name: "Example"}
			season := localstream.SeasonInfo{ID: "season", Number: 2}
			episode := localstream.EpisodeInfo{ID: "episode", Number: 3, Name: "Pilot"}
			progress := localstream.WatchstateInfo{Position: 12.5}
			if origin == path.Home {
				a.router.SetState(&homeState{})
				a.ContinueEpisode(localstream.EpisodeWatchstateResponse{
					ID: "watchstate", ShowInfo: show, SeasonInfo: season, EpisodeInfo: episode, WatchstateInfo: progress,
				})
			} else {
				episode.Watchstate = progress
				a.openEpisodePlayer(&show, season, &episode)
			}
			p := a.playback
			if p == nil || a.router.Path() != "/shows/watch/episode" {
				t.Fatalf("episode did not open: %s", a.router.Path())
			}
			defer a.closePlayer()
			if p.player.State().Position != 12500*time.Millisecond {
				t.Error("did not resume at the saved position")
			}
			p.saveProgress(video.State{Position: 30 * time.Second, Duration: 120 * time.Second})
			if p.savedAt != 30*time.Second || (origin != path.Home && episode.Watchstate.Percentage != 25) {
				t.Error("progress was not updated")
			}
			if !a.router.Back() || a.router.Path() != origin {
				t.Error("Back did not restore the original screen")
			}
			if origin == path.Home && a.router.State() != nil {
				t.Error("stale Continue Shows data retained")
			}
		})
	}
}
