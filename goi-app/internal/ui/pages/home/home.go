package home

import (
	"fmt"
	"slices"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type collectionGrid struct {
	items     []goi.CollectionItem
	selection goi.Selection
}

type homeData struct {
	continueShowsResult     []localstream.EpisodeWatchstateResponse
	continueShowsCollection []goi.CollectionItem
	continueShowsSelected   goi.Selection

	continueMoviesResult     []localstream.MovieWatchstateResponse
	continueMoviesCollection []goi.CollectionItem
	continueMovieSelected    goi.Selection

	recentShows, recentMovies     collectionGrid
	showsRevision, moviesRevision uint64

	homeScrollOffset float32
}

type HomePage struct {
	*app.AppContext
	data    *homeData
	pending <-chan homeResult
	err     error
}

type homeResult struct {
	data *homeData
	err  error
}

func NewHomePage(ctx *app.AppContext) *HomePage { return &HomePage{AppContext: ctx} }

func load(client *localstream.Localstream) (*homeData, error) {
	shows, err := client.LatestShowWatchstates()
	if err != nil {
		return nil, err
	}
	movies, err := client.LatestMovieWatchstates()
	if err != nil {
		return nil, err
	}
	data := &homeData{continueShowsResult: shows.Watchstates, continueMoviesResult: movies.Watchstates}
	for _, w := range shows.Watchstates {
		data.continueShowsCollection = append(data.continueShowsCollection, goi.CollectionItem{ID: w.ID})
	}
	for _, w := range movies.Watchstates {
		data.continueMoviesCollection = append(data.continueMoviesCollection, goi.CollectionItem{ID: w.ID})
	}
	return data, nil
}

func (p *HomePage) OnEnter() {
	p.err = nil
	result := make(chan homeResult, 1)
	p.pending = result
	client, waker := p.LClient, p.Waker
	go func() {
		data, err := load(client)
		result <- homeResult{data, err}
		waker.RequestRedraw()
	}()
}

func (p *HomePage) OnLeave() {
	// A late response belongs only to the visit that started the request.
	p.pending = nil
	p.data = nil
}

func (p *HomePage) Run(u *goi.UI) {
	if p.pending != nil {
		select {
		case result := <-p.pending:
			p.data, p.err, p.pending = result.data, result.err, nil
		default:
			u.Label("Loading…")
			return
		}
	}
	if p.err != nil {
		u.Label(p.err.Error())
		if u.Button("retry-home", "Retry") {
			p.OnEnter()
		}
		return
	}
	state := p.data
	u.ScrollArea("home-scroll", u.AvailableHeight(), &state.homeScrollOffset, func(u *goi.UI) {
		showsResult := ui.DrawHomeRow(u, "continue_shows_grid", "Continue Shows", state.continueShowsCollection, &state.continueShowsSelected, 4, func(u *goi.UI, cc goi.CollectionCell) {
			var result localstream.EpisodeWatchstateResponse
			for _, r := range state.continueShowsResult {
				if r.ID == cc.Item.ID {
					result = r
					break
				}
			}

			if result.ShowInfo.MediumImageUrl != "" {
				p.DrawWebImage(u, result.ShowInfo.MediumImageUrl, 2.0/3)
			}
			if result.Position > 0 {
				u.Progress(float32(result.Percentage) / 100)
			}
			u.Label(result.ShowInfo.Name, ui.PosterTitleStyle(u))
			episode := fmt.Sprintf("S%d:E%d %s", result.SeasonInfo.Number, result.EpisodeInfo.Number, result.EpisodeInfo.Name)
			u.Label(episode, ui.PosterDetailStyle(u, 2))
		})

		if showsResult.Activated != "" {
			for _, item := range state.continueShowsResult {
				if item.ID == showsResult.Activated {
					item.EpisodeInfo.Watchstate = item.WatchstateInfo
					p.PlayEpisode(&item.ShowInfo, item.SeasonInfo, &item.EpisodeInfo)
					return
				}
			}
		}

		result := ui.DrawHomeRow(u, "continue_movies_grid", "Continue Movies", state.continueMoviesCollection, &state.continueMovieSelected, 3, func(u *goi.UI, cc goi.CollectionCell) {
			var result localstream.MovieWatchstateResponse
			for _, r := range state.continueMoviesResult {
				if r.ID == cc.Item.ID {
					result = r
					break
				}
			}

			if result.MovieInfo.MediumImageUrl != "" {
				p.DrawWebImage(u, result.MovieInfo.MediumImageUrl, 2.0/3)
			}
			if result.Position > 0 {
				u.Progress(float32(result.Percentage) / 100)
			}
			ui.DrawPosterCaption(u, result.MovieInfo.Name, result.MovieInfo.Year)
		})

		if result.Activated != "" {
			var res localstream.MovieWatchstateResponse
			for _, r := range state.continueMoviesResult {
				if r.ID == result.Activated {
					res = r
					break
				}
			}
			p.SwitchPage(path.WithID(path.Movies, res.MovieInfo.ID))
		}

		// Keep the library's source order intact for the alphabetical grids.
		shows, revision := p.LClient.Shows()
		if revision != state.showsRevision {
			shows = slices.Clone(shows)
			slices.SortStableFunc(shows, func(a, b *localstream.ShowInfo) int {
				return b.CreatedAt.Compare(a.CreatedAt)
			})
			state.recentShows.items = nil
			for _, show := range shows[:min(len(shows), 10)] {
				state.recentShows.items = append(state.recentShows.items, goi.CollectionItem{ID: show.ID})
			}
			state.showsRevision = revision
		}

		result = ui.DrawHomeRow(u, "recent_show_grid", "Recent Shows", state.recentShows.items, &state.recentShows.selection, 3, func(u *goi.UI, cc goi.CollectionCell) {
			show := p.LClient.Show(cc.Item.ID)
			if show == nil {
				u.Label("show not found")
				return
			}
			if show.MediumImageUrl != "" {
				p.DrawWebImage(u, show.MediumImageUrl, 2.0/3)
			}
			ui.DrawPosterCaption(u, show.Name, show.Year)
		})

		if result.Activated != "" {
			p.SwitchPage(path.WithID(path.Shows, result.Activated))
		}

		movies, revision := p.LClient.Movies()
		if revision != state.moviesRevision {
			movies = slices.Clone(movies)
			slices.SortStableFunc(movies, func(a, b *localstream.MovieInfo) int {
				return b.CreatedAt.Compare(a.CreatedAt)
			})
			state.recentMovies.items = nil
			for _, movie := range movies[:min(len(movies), 10)] {
				state.recentMovies.items = append(state.recentMovies.items, goi.CollectionItem{ID: movie.ID})
			}
			state.moviesRevision = revision
		}

		result = ui.DrawHomeRow(u, "recent_movies_grid", "Recent Movies", state.recentMovies.items, &state.recentMovies.selection, 3, func(u *goi.UI, cc goi.CollectionCell) {
			movie := p.LClient.Movie(cc.Item.ID)
			if movie == nil {
				u.Label("movie not found")
				return
			}
			if movie.MediumImageUrl != "" {
				p.DrawWebImage(u, movie.MediumImageUrl, 2.0/3)
			}
			if movie.Position > 0 {
				u.Progress(float32(movie.Percentage) / 100)
			}
			ui.DrawPosterCaption(u, movie.Name, movie.Year)
		})

		if result.Activated != "" {
			p.SwitchPage(path.WithID(path.Movies, result.Activated))
		}
	})
}
