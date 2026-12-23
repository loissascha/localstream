package app

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/goi/video"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

func (a *App) drawMoviePlayer(u *goi.UI) {
	if !a.openMovie.Playable {
		u.Label("Movie not playable")
		return
	}
	window := u.Window()
	fullscreen := window.State().Fullscreen

	u.Theme.Padding = 0

	video.Overlay(u, a.playingVideo, func(u *goi.UI) {
		label := "Fullscreen"
		if fullscreen {
			label = "Exit Fullscreen"
		}
		if u.Button("full", label) {
			window.SetFullscreen(!fullscreen)
		}
		video.Controls(u, "player_ontrol", a.playingVideo)
	})

	video.View(u, a.playingVideo, u.AvailableHeight())
}

func (a *App) drawMovieDetails(u *goi.UI) {
	movie := a.openMovie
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
		// player.Seek(0)
		a.playingVideo = player
		a.page = PageMoviePlayer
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
		a.openMovie = movie
		a.page = PageMovieDetails
	}
}
