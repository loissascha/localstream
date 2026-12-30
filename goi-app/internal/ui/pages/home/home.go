package home

import (
	"fmt"
	"slices"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui"
)

type collectionGrid struct {
	items     []goi.CollectionItem
	selection goi.Selection
}

type homeState struct {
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
	lclient *localstream.Localstream
	router  *goi.Router
	app     ui.App
}

func NewHomePage(app ui.App, lclient *localstream.Localstream, router *goi.Router) *HomePage {
	return &HomePage{
		app:     app,
		lclient: lclient,
		router:  router,
	}
}

func (p *HomePage) state() (*homeState, error) {
	state, _ := p.router.State().(*homeState)
	if state == nil {
		state = &homeState{}

		// calculate continue shows
		wrs, err := p.lclient.LatestShowWatchstates()
		if err != nil {
			return nil, err
		}
		state.continueShowsResult = wrs.Watchstates
		newCollection := []goi.CollectionItem{}
		for _, w := range wrs.Watchstates {
			newCollection = append(newCollection, goi.CollectionItem{
				ID: w.ID,
			})
		}
		state.continueShowsCollection = newCollection

		// calculate continue movies
		resp, err := p.lclient.LatestMovieWatchstates()
		if err != nil {
			return nil, err
		}
		state.continueMoviesResult = resp.Watchstates
		newCollection = []goi.CollectionItem{}
		for _, w := range resp.Watchstates {
			newCollection = append(newCollection, goi.CollectionItem{
				ID: w.ID,
			})
		}
		state.continueMoviesCollection = newCollection

		p.router.SetState(state)
	}
	return state, nil
}

func (p *HomePage) Run(u *goi.UI) {
	if p.lclient == nil {
		u.Label("Lclient nil")
		return
	}

	state, err := p.state()
	if err != nil {
		u.Label("Error: " + err.Error())
		return
	}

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
				p.app.DrawWebImage(u, result.ShowInfo.MediumImageUrl, 2.0/3)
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
					p.app.ContinueEpisode(item)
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
				p.app.DrawWebImage(u, result.MovieInfo.MediumImageUrl, 2.0/3)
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
			movie := p.lclient.Movie(res.MovieInfo.ID)
			if movie != nil {
				p.app.OpenMovieID(movie.ID)
			}
		}

		// Keep the library's source order intact for the alphabetical grids.
		shows, revision := p.lclient.Shows()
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
			show := p.lclient.Show(cc.Item.ID)
			if show == nil {
				u.Label("show not found")
				return
			}
			if show.MediumImageUrl != "" {
				p.app.DrawWebImage(u, show.MediumImageUrl, 2.0/3)
			}
			ui.DrawPosterCaption(u, show.Name, show.Year)
		})

		if result.Activated != "" {
			p.app.OpenShowID(result.Activated)
		}

		movies, revision := p.lclient.Movies()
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
			movie := p.lclient.Movie(cc.Item.ID)
			if movie == nil {
				u.Label("movie not found")
				return
			}
			if movie.MediumImageUrl != "" {
				p.app.DrawWebImage(u, movie.MediumImageUrl, 2.0/3)
			}
			if movie.Position > 0 {
				u.Progress(float32(movie.Percentage) / 100)
			}
			ui.DrawPosterCaption(u, movie.Name, movie.Year)
		})

		if result.Activated != "" {
			p.app.OpenMovieID(result.Activated)
		}
	})
}
