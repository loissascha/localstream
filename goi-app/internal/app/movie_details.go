package app

import (
	"github.com/loissascha/goi"
)

func (a *App) drawMovieDetails(u *goi.UI, movieId string) {
	movie := a.lclient.Movie(movieId)
	if movie == nil {
		u.Label("Movie not found.")
		return
	}
	u.Label(movie.Name)
	u.Label(movie.Description)
	if !movie.Playable {
		u.Label("Movie not playable")
		return
	}
	split := u.Split(goi.Fixed(200))
	if split[0].Button("play_movie", "Player", u.PrimaryButton()) {
		a.openMoviePlayer(movie)
	}
}
