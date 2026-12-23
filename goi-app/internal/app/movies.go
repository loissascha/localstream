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
	window := u.Window()
	fullscreen := window.State().Fullscreen

	video.Overlay(u, a.playingVideo, func(u *goi.UI) {
		s := a.playingVideo.State()
		toggle := func() {
			if s.Playing {
				a.playingVideo.Pause()
			} else {
				a.playingVideo.Play()
			}
		}

		label := "Fullscreen"
		if fullscreen {
			label = "Exit Fullscreen"
		}
		if u.Button("fullscreen_toggle_button", label) {
			window.SetFullscreen(!fullscreen)
		}

		if u.KeyPressed('F') {
			window.SetFullscreen(!fullscreen)
		}
		if u.KeyPressed('K') || u.Shortcut(goi.ModNone, goi.KeySpace) {
			toggle()
		}
		if u.Shortcut(goi.ModNone, goi.KeyEscape) {
			if fullscreen {
				window.SetFullscreen(false)
			}
		}
		if u.KeyPressed('J') {
			a.playingVideo.Seek(s.Position - 10*time.Second)
		}
		if u.KeyPressed('L') {
			a.playingVideo.Seek(s.Position + 10*time.Second)
		}

		// video.Controls(u, "player_ontrol", a.playingVideo)
	})
}

func (a *App) drawMovieDetails(u *goi.UI, movieId string) {
	movie := a.lclient.Movie(movieId)
	if movie == nil {
		u.Label("Movie not found.")
		return
	}
	if u.Button("play_movie", "Player", u.PrimaryButton()) {
		url := a.lclient.GetMoviePlaybackUrl(movie.ID)
		player, err := video.Open(url)
		if err != nil {
			panic(err)
		}
		a.playingVideo = player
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

	surface := u.Theme.Surface
	u.Theme.Surface = u.Theme.Background
	result := u.GridView("movie_elements_grid", a.movieCollection, &a.selectedMovieElement, u.AvailableHeight(), goi.CollectionOptions{
		ActivateOnSingleClick: true,
		MinCellWidth:          ELEMENTS_GRID_MIN_CELL_WIDTH,
		Style: goi.ListStyle{
			FocusIndicator:  goi.FocusNone,
			HoverBackground: goi.Solid(surface),
			RowHeight:       ELEMENTS_GRID_ROW_HEIGHT,
		},
		Layout: func(u *goi.UI, cc goi.CollectionCell) {
			u.Theme.Gap = 0
			movie := a.lclient.Movie(cc.Item.ID)
			if movie != nil {
				image := a.imageCache.GetCachedWebImage(movie.MediumImageUrl)
				u.Image(image, 400, goi.ImageContain)
			}
			u.Label(cc.Item.Label, goi.LabelStyle{
				Align: goi.AlignCenter,
			})
		},
	})
	u.Theme.Surface = surface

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
