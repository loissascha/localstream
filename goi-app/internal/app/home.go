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

	selectedRecentShow  goi.Selection
	selectedRecentMovie goi.Selection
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

	u.Label("Continue Shows")
	showsResult := drawHomeGrid(u, "continue_shows_grid", state.continueShowsCollection, &state.continueShowsSelected, func(u *goi.UI, cc goi.CollectionCell) {
		var result localstream.EpisodeWatchstateResponse
		for _, r := range state.continueShowsResult {
			if r.ID == cc.Item.ID {
				result = r
				break
			}
		}

		if result.ShowInfo.MediumImageUrl != "" {
			image := a.imageCache.GetCachedWebImage(result.ShowInfo.MediumImageUrl)
			u.ImageRatio(image, 2.0/3, goi.ImageContain)
		}
		if result.Position > 0 {
			u.Progress(float32(result.Percentage) / 100)
		}
		u.Label(result.ShowInfo.Name, goi.LabelStyle{
			MaxLines: 2,
			Ellipsis: true,
			Align:    goi.AlignCenter,
			Wrap:     true,
			Height:   26,
			FontSize: 18,
		})
		u.Label(fmt.Sprintf("S%d:E%d %s", result.SeasonInfo.Number, result.EpisodeInfo.Number, result.EpisodeInfo.Name), goi.LabelStyle{
			MaxLines: 2,
			Ellipsis: true,
			Align:    goi.AlignCenter,
			Wrap:     true,
			Height:   22,
		})
	})

	if showsResult.Activated != "" {
		for _, item := range state.continueShowsResult {
			if item.ID == showsResult.Activated {
				a.continueEpisode(item)
				return
			}
		}
	}

	u.Label("Continue Movies")
	result := drawHomeGrid(u, "continue_movies_grid", state.continueMoviesCollection, &state.continueMovieSelected, func(u *goi.UI, cc goi.CollectionCell) {
		var result localstream.MovieWatchstateResponse
		for _, r := range state.continueMoviesResult {
			if r.ID == cc.Item.ID {
				result = r
				break
			}
		}

		if result.MovieInfo.MediumImageUrl != "" {
			image := a.imageCache.GetCachedWebImage(result.MovieInfo.MediumImageUrl)
			u.ImageRatio(image, 2.0/3, goi.ImageContain)
		}
		if result.Position > 0 {
			u.Progress(float32(result.Percentage) / 100)
		}
		u.Label(result.MovieInfo.Name, goi.LabelStyle{
			MaxLines: 2,
			Ellipsis: true,
			Align:    goi.AlignCenter,
			Wrap:     true,
			Height:   24,
			FontSize: 18,
		})
		u.Label(fmt.Sprintf("%d", result.MovieInfo.Year), goi.LabelStyle{
			Align:  goi.AlignCenter,
			Wrap:   true,
			Height: 22,
		})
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

	// calculate most recent shows
	shows, _ := a.lclient.Shows()
	slices.SortFunc(shows, func(a, b *localstream.ShowInfo) int {
		if a.CreatedAt.Before(b.CreatedAt) {
			return 1
		}
		if b.CreatedAt.Before(a.CreatedAt) {
			return -1
		}
		return 0
	})
	shows = shows[:min(len(shows), 10)]
	newShows := []goi.CollectionItem{}
	for _, show := range shows {
		newShows = append(newShows, goi.CollectionItem{
			ID: show.ID,
		})
	}

	u.Label("Recent Shows")
	result = drawHomeGrid(u, "recent_show_grid", newShows, &state.selectedRecentShow, func(u *goi.UI, cc goi.CollectionCell) {
		show := a.lclient.Show(cc.Item.ID)
		if show == nil {
			u.Label("show not found")
			return
		}
		if show.MediumImageUrl != "" {
			image := a.imageCache.GetCachedWebImage(show.MediumImageUrl)
			u.ImageRatio(image, 2.0/3, goi.ImageContain)
		}
		u.Label(show.Name, goi.LabelStyle{
			MaxLines: 2,
			Ellipsis: true,
			Align:    goi.AlignCenter,
			Wrap:     true,
			Height:   22,
		})
	})

	if result.Activated != "" {
		a.openShowID(result.Activated)
	}

	// calculate most recent movies
	movies, _ := a.lclient.Movies()
	slices.SortFunc(movies, func(a, b *localstream.MovieInfo) int {
		if a.CreatedAt.Before(b.CreatedAt) {
			return 1
		}
		if b.CreatedAt.Before(a.CreatedAt) {
			return -1
		}
		return 0
	})
	movies = movies[:min(len(movies), 10)]
	newMovies := []goi.CollectionItem{}
	for _, movie := range movies {
		newMovies = append(newMovies, goi.CollectionItem{
			ID: movie.ID,
		})
	}

	u.Label("Recent Movies")
	result = drawHomeGrid(u, "recent_movies_grid", newMovies, &state.selectedRecentMovie, func(u *goi.UI, cc goi.CollectionCell) {
		movie := a.lclient.Movie(cc.Item.ID)
		if movie == nil {
			u.Label("movie not found")
			return
		}
		if movie.MediumImageUrl != "" {
			image := a.imageCache.GetCachedWebImage(movie.MediumImageUrl)
			u.ImageRatio(image, 2.0/3, goi.ImageContain)
		}
		if movie.Position > 0 {
			u.Progress(float32(movie.Percentage) / 100)
		}
		u.Label(movie.Name, goi.LabelStyle{
			MaxLines: 2,
			Ellipsis: true,
			Align:    goi.AlignCenter,
			Wrap:     true,
			Height:   22,
		})
	})

	if result.Activated != "" {
		a.openMovieID(result.Activated)
	}
}

func (a *App) continueEpisode(item localstream.EpisodeWatchstateResponse) {
	item.EpisodeInfo.Watchstate = item.WatchstateInfo
	// Reload Continue Shows on return, as the next episode may now be due.
	a.router.SetState(nil)
	a.openEpisodePlayer(&item.ShowInfo, item.SeasonInfo, &item.EpisodeInfo)
}
