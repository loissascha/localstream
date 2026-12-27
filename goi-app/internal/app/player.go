package app

import (
	"fmt"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type playback struct {
	path, title string
	player      *video.Player
	lastSave    time.Time
	savedAt     time.Duration
	ended       bool
	save        func(position, duration float64) error
}

func (a *App) openMoviePlayer(movie *localstream.MovieInfo) {
	client := a.lclient
	position := movie.Position
	if movie.Finished {
		position = 0
	}
	a.openPlayer(PathMovies+"/watch/"+movie.ID, movie.Name, client.GetMoviePlaybackUrl(movie.ID), position,
		func(position, duration float64) error {
			info, err := client.SaveMovieWatchstate(localstream.SaveMovieWatchstateRequest{
				MovieID: movie.ID, Position: position, Duration: duration,
			})
			if err == nil {
				movie.Position, movie.Duration, movie.Percentage = info.Position, info.Duration, info.Percentage
			}
			return err
		})
}

func (a *App) openEpisodePlayer(show *localstream.ShowInfo, season localstream.SeasonInfo, episode *localstream.EpisodeInfo) {
	client := a.lclient
	title := fmt.Sprintf("%s · S%d:E%d %s", show.Name, season.Number, episode.Number, episode.Name)
	position := episode.Watchstate.Position
	if episode.Watchstate.Finished {
		position = 0
	}
	a.openPlayer(PathShows+"/watch/"+episode.ID, title, client.GetEpisodePlaybackUrl(episode.ID), position,
		func(position, duration float64) error {
			info, err := client.SaveEpisodeWatchstate(localstream.SaveEpisodeWatchstateRequest{
				ShowID: show.ID, SeasonID: season.ID, EpisodeID: episode.ID,
				Position: position, Duration: duration,
			})
			if err == nil {
				episode.Watchstate = info.WatchstateInfo
			}
			return err
		})
}

func (a *App) openPlayer(path, title, source string, position float64, save func(float64, float64) error) {
	player, err := video.Open(source)
	if err != nil {
		fmt.Println("error opening video:", err)
		return
	}
	if !a.router.Push(path) {
		player.Close()
		return
	}
	resume := time.Duration(position * float64(time.Second))
	if resume > 0 {
		player.Seek(resume)
	}
	a.playback = &playback{path: path, title: title, player: player, save: save, savedAt: resume, lastSave: time.Now()}
}

func (p *playback) saveProgress(state video.State) {
	if state.Err != nil || state.Duration <= 0 || state.Position <= 0 || state.Position == p.savedAt {
		return
	}
	p.lastSave = time.Now()
	if err := p.save(state.Position.Seconds(), state.Duration.Seconds()); err != nil {
		fmt.Println("error sending watchstate:", err)
		return
	}
	p.savedAt = state.Position
}

func (a *App) closePlayer() {
	p := a.playback
	p.saveProgress(p.player.State())
	p.player.Close()
	a.playback = nil
}

func (a *App) drawPlayer(u *goi.UI) {
	p := a.playback
	if p == nil {
		// A history entry can outlive its player.
		a.router.Replace(PathHome)
		return
	}
	a.drawVideoOverlay(u, p.player, p.title, func() {
		a.router.Replace(PathHome)
	}, func() {
		a.router.Back()
	})
	if a.router.Path() != p.path {
		a.closePlayer()
		return
	}
	state := p.player.State()
	if (state.Ended && !p.ended) || (state.Playing && time.Since(p.lastSave) >= 15*time.Second) {
		p.saveProgress(state)
	}
	p.ended = state.Ended
}
