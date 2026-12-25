package app

import (
	"fmt"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
)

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
