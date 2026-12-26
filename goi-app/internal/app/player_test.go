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

	for _, origin := range []string{PathHome, PathShows + "/show"} {
		t.Run(origin, func(t *testing.T) {
			a := &App{router: goi.NewRouter(origin), lclient: localstream.NewLocalstream(server.URL)}
			show := localstream.ShowInfo{ID: "show", Name: "Example"}
			season := localstream.SeasonInfo{ID: "season", Number: 2}
			episode := localstream.EpisodeInfo{ID: "episode", Number: 3, Name: "Pilot"}
			progress := localstream.WatchstateInfo{Position: 12.5}
			if origin == PathHome {
				a.router.SetState(&homeState{})
				a.continueEpisode(localstream.EpisodeWatchstateResponse{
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
			if p.savedAt != 30*time.Second || (origin != PathHome && episode.Watchstate.Percentage != 25) {
				t.Error("progress was not updated")
			}
			if !a.router.Back() || a.router.Path() != origin {
				t.Error("Back did not restore the original screen")
			}
			if origin == PathHome && a.router.State() != nil {
				t.Error("stale Continue Shows data retained")
			}
		})
	}
}
