package app

import (
	"fmt"
	"slices"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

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

func (a *App) drawHome(u *goi.UI) {
	state, _ := a.router.State().(*homeState)
	if state == nil {
		state = &homeState{}

		// calculate continue shows
		wrs, err := a.lclient.LatestShowWatchstates()
		if err != nil {
			u.Label(err.Error())
			return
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
		resp, err := a.lclient.LatestMovieWatchstates()
		if err != nil {
			u.Label(err.Error())
			return
		}
		state.continueMoviesResult = resp.Watchstates
		newCollection = []goi.CollectionItem{}
		for _, w := range resp.Watchstates {
			newCollection = append(newCollection, goi.CollectionItem{
				ID: w.ID,
			})
		}
		state.continueMoviesCollection = newCollection

		a.router.SetState(state)
	}

	u.ScrollArea("home-scroll", u.AvailableHeight(), &state.homeScrollOffset, func(u *goi.UI) {
		showsResult := drawHomeRow(u, "continue_shows_grid", "Continue Shows", state.continueShowsCollection, &state.continueShowsSelected, 4, func(u *goi.UI, cc goi.CollectionCell) {
			var result localstream.EpisodeWatchstateResponse
			for _, r := range state.continueShowsResult {
				if r.ID == cc.Item.ID {
					result = r
					break
				}
			}

			if result.ShowInfo.MediumImageUrl != "" {
				a.drawWebImage(u, result.ShowInfo.MediumImageUrl, 2.0/3)
			}
			if result.Position > 0 {
				u.Progress(float32(result.Percentage) / 100)
			}
			u.Label(result.ShowInfo.Name, gridLabelStyle(u.Height, 18, 26, 2))
			episode := fmt.Sprintf("S%d:E%d %s", result.SeasonInfo.Number, result.EpisodeInfo.Number, result.EpisodeInfo.Name)
			u.Label(episode, gridLabelStyle(u.Height, u.Theme.FontSize, 22, 2))
		})

		if showsResult.Activated != "" {
			for _, item := range state.continueShowsResult {
				if item.ID == showsResult.Activated {
					a.continueEpisode(item)
					return
				}
			}
		}

		result := drawHomeRow(u, "continue_movies_grid", "Continue Movies", state.continueMoviesCollection, &state.continueMovieSelected, 3, func(u *goi.UI, cc goi.CollectionCell) {
			var result localstream.MovieWatchstateResponse
			for _, r := range state.continueMoviesResult {
				if r.ID == cc.Item.ID {
					result = r
					break
				}
			}

			if result.MovieInfo.MediumImageUrl != "" {
				a.drawWebImage(u, result.MovieInfo.MediumImageUrl, 2.0/3)
			}
			if result.Position > 0 {
				u.Progress(float32(result.Percentage) / 100)
			}
			u.Label(result.MovieInfo.Name, gridLabelStyle(u.Height, 18, 24, 2))
			u.Label(fmt.Sprintf("%d", result.MovieInfo.Year), gridLabelStyle(u.Height, u.Theme.FontSize, 22, 0))
		})

		if result.Activated != "" {
			var res localstream.MovieWatchstateResponse
			for _, r := range state.continueMoviesResult {
				if r.ID == result.Activated {
					res = r
					break
				}
			}
			movie := a.lclient.Movie(res.MovieInfo.ID)
			if movie != nil {
				a.openMovieID(movie.ID)
			}
		}

		// Keep the library's source order intact for the alphabetical grids.
		shows, revision := a.lclient.Shows()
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

		result = drawHomeRow(u, "recent_show_grid", "Recent Shows", state.recentShows.items, &state.recentShows.selection, 2, func(u *goi.UI, cc goi.CollectionCell) {
			show := a.lclient.Show(cc.Item.ID)
			if show == nil {
				u.Label("show not found")
				return
			}
			if show.MediumImageUrl != "" {
				a.drawWebImage(u, show.MediumImageUrl, 2.0/3)
			}
			u.Label(show.Name, gridLabelStyle(u.Height, u.Theme.FontSize, 22, 2))
		})

		if result.Activated != "" {
			a.openShowID(result.Activated)
		}

		movies, revision := a.lclient.Movies()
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

		result = drawHomeRow(u, "recent_movies_grid", "Recent Movies", state.recentMovies.items, &state.recentMovies.selection, 2, func(u *goi.UI, cc goi.CollectionCell) {
			movie := a.lclient.Movie(cc.Item.ID)
			if movie == nil {
				u.Label("movie not found")
				return
			}
			if movie.MediumImageUrl != "" {
				a.drawWebImage(u, movie.MediumImageUrl, 2.0/3)
			}
			if movie.Position > 0 {
				u.Progress(float32(movie.Percentage) / 100)
			}
			u.Label(movie.Name, gridLabelStyle(u.Height, u.Theme.FontSize, 22, 2))
		})

		if result.Activated != "" {
			a.openMovieID(result.Activated)
		}
	})

}

func (a *App) continueEpisode(item localstream.EpisodeWatchstateResponse) {
	item.EpisodeInfo.Watchstate = item.WatchstateInfo
	// Reload Continue Shows on return, as the next episode may now be due.
	a.router.SetState(nil)
	a.openEpisodePlayer(&item.ShowInfo, item.SeasonInfo, &item.EpisodeInfo)
}
