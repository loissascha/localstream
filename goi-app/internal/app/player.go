package app

import (
	"fmt"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type playback struct {
	path, title string
	player      *video.Player
	lastSave    time.Time
	savedAt     time.Duration
	ended       bool
	save        func(position, duration float64) error
	lookupNext  func() *nextEpisode
	pending     chan *nextEpisode
	next        *nextEpisode
}

type nextEpisode struct {
	show    *localstream.ShowInfo
	season  localstream.SeasonInfo
	episode localstream.EpisodeInfo
}

type playerPage struct {
	app      *App
	playback *playback
	overlay  videoOverlayState
}

func (p *playerPage) OnEnter() {
	p.overlay = videoOverlayState{volume: 1, focusPlay: true}
}

func (p *playerPage) OnLeave() {
	if p.playback != nil && p.app.playback == p.playback {
		p.app.closePlayer()
	}
	p.playback = nil
}

func (a *App) PlayMovie(movie *localstream.MovieInfo) {
	client := a.apx.LClient
	position := movie.Position
	if movie.Finished {
		position = 0
	}
	a.openPlayer(path.WithID(path.Movies+"/watch", movie.ID), movie.Name, client.GetMoviePlaybackUrl(movie.ID), position,
		func(position, duration float64) error {
			info, err := client.SaveMovieWatchstate(localstream.SaveMovieWatchstateRequest{
				MovieID: movie.ID, Position: position, Duration: duration,
			})
			if err == nil {
				movie.Position, movie.Duration, movie.Percentage, movie.Finished = info.Position, info.Duration, info.Percentage, info.Finished
				if cached := client.Movie(movie.ID); cached != nil && cached != movie {
					cached.Position, cached.Duration, cached.Percentage, cached.Finished = info.Position, info.Duration, info.Percentage, info.Finished
				}
			}
			return err
		})
}

func (a *App) PlayEpisode(show *localstream.ShowInfo, season localstream.SeasonInfo, episode *localstream.EpisodeInfo) {
	client := a.apx.LClient
	title := fmt.Sprintf("%s · S%d:E%d %s", show.Name, season.Number, episode.Number, episode.Name)
	position := episode.Watchstate.Position
	if episode.Watchstate.Finished {
		position = 0
	}
	p := a.openPlayer(path.WithID(path.Shows+"/watch", episode.ID), title, client.GetEpisodePlaybackUrl(episode.ID), position,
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
	if p == nil {
		return
	}
	p.lookupNext = func() *nextEpisode {
		next, err := client.NextEpisode(episode.ID)
		if err != nil || next.ID == "" || next.ID == episode.ID || next.SeasonID == "" {
			return nil
		}
		nextSeason := season
		if next.SeasonID != season.ID {
			nextSeason, err = client.Season(next.SeasonID)
			if err != nil || nextSeason.ID != next.SeasonID {
				return nil
			}
		}
		return &nextEpisode{show: show, season: nextSeason, episode: next}
	}
}

func (p *playback) nextEpisode(state video.State, waker goi.Waker) *nextEpisode {
	if state.Err != nil || state.Duration <= 0 || state.Duration-state.Position > 3*time.Minute {
		return nil
	}
	if lookup := p.lookupNext; lookup != nil {
		p.lookupNext = nil
		// A buffered result belongs to this player, even if it closes during the request.
		result := make(chan *nextEpisode, 1)
		p.pending = result
		go func() {
			result <- lookup()
			waker.RequestRedraw()
		}()
	}
	select {
	case p.next = <-p.pending:
		p.pending = nil
	default:
	}
	return p.next
}

func (a *App) openPlayer(path, title, source string, position float64, save func(float64, float64) error) *playback {
	player, err := video.Open(source)
	if err != nil {
		fmt.Println("error opening video:", err)
		return nil
	}
	if path == a.router.Path() || a.SwitchPage(path) != nil {
		player.Close()
		return nil
	}
	if a.playback != nil {
		a.closePlayer()
	}
	resume := time.Duration(position * float64(time.Second))
	if resume > 0 {
		player.Seek(resume)
	}
	a.playback = &playback{path: path, title: title, player: player, save: save, savedAt: resume, lastSave: time.Now()}
	return a.playback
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

func (page *playerPage) Run(u *goi.UI) {
	a, p := page.app, page.playback
	state := p.player.State()
	next := p.nextEpisode(state, u.Waker())
	advance := page.drawVideoOverlay(u, p.player, state, p.title, next != nil, func() {
		a.SwitchPage(path.Home)
	}, a.back)
	if a.router.Path() != p.path {
		return
	}
	if advance && next != nil {
		a.PlayEpisode(next.show, next.season, &next.episode)
		return
	}
	state = p.player.State()
	if (state.Ended && !p.ended) || (state.Playing && time.Since(p.lastSave) >= 15*time.Second) {
		p.saveProgress(state)
	}
	p.ended = state.Ended
}
