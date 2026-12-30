package ui

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type App interface {
	OpenMovieID(movieID string)
	OpenShowID(showID string)
	ContinueEpisode(episode localstream.EpisodeWatchstateResponse)
	DrawWebImage(u *goi.UI, imageUrl string, ratio float32)
	SwitchPage(newPage string) error
}
