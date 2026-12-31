package pages

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
)

type MovieDetails struct {
	lifecycle
	*app.AppContext
	ID    string
	movie *localstream.MovieInfo
}

func (a *MovieDetails) Run(u *goi.UI) {
	movie := a.LClient.Movie(a.ID)
	if movie == nil {
		if a.movie == nil {
			info, err := a.LClient.MovieDetails(a.ID)
			if err != nil {
				u.Label(err.Error())
				return
			}
			a.movie = &info
		}
		movie = a.movie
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
		a.PlayMovie(movie)
	}
}
