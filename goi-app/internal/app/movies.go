package app

import (
	"fmt"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

func (a *App) drawMoviePlayer(u *goi.UI, movieId string) {
	movie := a.lclient.Movie(movieId)
	if !movie.Playable {
		u.Label("Movie not playable")
		return
	}
	a.drawVideoOverlay(u, a.playingVideo, movie.Name, func() {
		a.router.Push(PathHome)
		a.playingVideo.Close()
		a.playingVideo = nil
	}, func() {
		a.router.Push(fmt.Sprintf("%s/%s", PathMovies, movie.ID))
		a.playingVideo.Close()
		a.playingVideo = nil
	})

	if a.playingVideo == nil {
		return
	}

	// check if enough time has passed to send watchstate
	state := a.playingVideo.State()
	if time.Since(a.lastWatchstateSent) > 15*time.Second && state.Playing {
		a.lastWatchstateSent = time.Now()
		// fmt.Println("sending watchstate", movieId, state.Position.Seconds(), state.Duration.Seconds())
		watchstateInfo, err := a.lclient.SaveMovieWatchstate(localstream.SaveMovieWatchstateRequest{
			MovieID:  movieId,
			Position: state.Position.Seconds(),
			Duration: state.Duration.Seconds(),
			Finished: false,
		})
		if err != nil {
			fmt.Println("error sending watchstate:", err)
		} else {
			movie.Position = watchstateInfo.Position
			movie.Duration = watchstateInfo.Duration
			movie.Percentage = watchstateInfo.Percentage
		}
	}
}

func (a *App) drawMovieDetails(u *goi.UI, movieId string) {
	movie := a.lclient.Movie(movieId)
	if movie == nil {
		u.Label("Movie not found.")
		return
	}
	u.Label(movie.Name)
	u.Label(movie.Description)
	split := u.Split(goi.Fixed(200))
	if split[0].Button("play_movie", "Player", u.PrimaryButton()) {
		url := a.lclient.GetMoviePlaybackUrl(movie.ID)
		player, err := video.Open(url)
		if err != nil {
			panic(err)
		}
		a.playingVideo = player
		if movie.Position > 0 {
			player.Seek(time.Duration(movie.Position * float64(time.Second)))
		}
		a.router.Push(fmt.Sprintf("%s/watch/%s", PathMovies, movie.ID))
	}
}

func (a *App) buildMovieCollection(movies []*localstream.MovieInfo, revision uint64) {
	items := make([]goi.CollectionItem, 0, len(movies))
	for _, movie := range movies {
		items = append(items, goi.CollectionItem{
			ID:    movie.ID,
			Label: movie.Name,
		})
	}
	a.movieCollection = items
	a.movieCollectionRevision = revision
}

func (a *App) drawMovies(u *goi.UI) {
	movies, revision := a.lclient.Movies()
	if revision != a.movieCollectionRevision {
		a.buildMovieCollection(movies, revision)
	}

	result := drawGrid(u, a.movieCollection, &a.selectedMovieElement, func(u *goi.UI, cc goi.CollectionCell) {
		u.Theme.Gap = 0
		movie := a.lclient.Movie(cc.Item.ID)
		if movie != nil {
			if movie.MediumImageUrl != "" {
				image := a.imageCache.GetCachedWebImage(movie.MediumImageUrl)
				u.ImageRatio(image, 2.0/3, goi.ImageContain)
			}
			if movie.Position > 0 {
				u.Progress(float32(movie.Percentage) / 100)
			}
		}
		u.Label(cc.Item.Label, goi.LabelStyle{
			Align:  goi.AlignCenter,
			Wrap:   true,
			Height: 22,
		})
	})

	if result.Activated != "" {
		a.openMovieID(result.Activated)
	}
}

func (a *App) openMovieID(id string) {
	movie := a.lclient.Movie(id)
	if movie != nil {
		a.router.Push(fmt.Sprintf("%s/%s", PathMovies, id))
	}
}
