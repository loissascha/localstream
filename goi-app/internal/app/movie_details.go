package app

import (
	"github.com/loissascha/goi"
)

func (a *App) updateMovieDetails() {
	if a.goToServerSelectionIfNoActiveServer() {
		return
	}
	if a.goToProfileSelectionIfNoAtiveProfile() {
		return
	}
}

func (a *App) drawMovieDetails(u *goi.UI, movieId string) {
	movie := a.lclient.Movie(movieId)
	if movie == nil {
		u.Label("Movie not found.")
		return
	}
	cols := u.Split(goi.Flex(1), goi.Flex(3))
	if movie.MediumImageUrl != "" {
		a.DrawWebImage(cols[0], movie.MediumImageUrl, 2.0/3)
	}
	cols[1].Label(movie.Name)
	cols[1].Label(movie.Description)
	if !movie.Playable {
		cols[1].Label("Movie not playable")
		return
	}
	split := cols[1].Split(goi.Fixed(200))
	if split[0].Button("play_movie", "Play", u.PrimaryButton()) {
		a.openMoviePlayer(movie)
	}
}
