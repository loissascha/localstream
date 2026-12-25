package app

import (
	"fmt"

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
		fmt.Println("continue movies", state.continueMoviesResult, state.continueMoviesCollection)

		a.router.SetState(state)
	}

	u.Label("Continue Shows")
	drawGrid(u, "continue_shows_grid", 300, state.continueShowsCollection, &state.continueShowsSelected, func(u *goi.UI, cc goi.CollectionCell) {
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
			Align:    goi.AlignCenter,
			Wrap:     true,
			Height:   26,
			FontSize: 18,
		})
		u.Label(fmt.Sprintf("S%d:E%d %s", result.SeasonInfo.Number, result.EpisodeInfo.Number, result.EpisodeInfo.Name), goi.LabelStyle{
			Align:  goi.AlignCenter,
			Wrap:   true,
			Height: 22,
		})
	})

	u.Label("Continue Movies")
	fmt.Println("drawing movies", len(state.continueMoviesCollection))
	drawGrid(u, "continue_movies_grid", 300, state.continueMoviesCollection, &state.continueMovieSelected, func(u *goi.UI, cc goi.CollectionCell) {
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
			fmt.Println("draw image movie")
		}
		if result.Position > 0 {
			u.Progress(float32(result.Percentage) / 100)
			fmt.Println("draw progress movie")
		}
		u.Label(result.MovieInfo.Name, goi.LabelStyle{
			Align:    goi.AlignCenter,
			Wrap:     true,
			Height:   26,
			FontSize: 18,
		})
		u.Label(fmt.Sprintf("%d", result.MovieInfo.Year), goi.LabelStyle{
			Align:  goi.AlignCenter,
			Wrap:   true,
			Height: 22,
		})
		fmt.Println("finished draw movie")
	})

	u.Label("Recent Shows")
	u.Label("Recent Movies")
}
