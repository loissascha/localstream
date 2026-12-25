package app

import (
	"fmt"
	"time"

	"github.com/loissascha/goi"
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
