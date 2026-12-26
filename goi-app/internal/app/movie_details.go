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
	cols := u.Split(goi.Flex(1), goi.Flex(3))
	if movie.MediumImageUrl != "" {
		image := a.imageCache.GetCachedWebImage(movie.MediumImageUrl)
		cols[0].ImageRatio(image, 2.0/3, goi.ImageContain)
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
