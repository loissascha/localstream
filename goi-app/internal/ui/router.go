package ui

import "github.com/loissascha/localstream/goi-app/internal/localstream"

type App interface {
	SwitchPage(newPage string) error
	PlayMovie(*localstream.MovieInfo)
	PlayEpisode(*localstream.ShowInfo, localstream.SeasonInfo, *localstream.EpisodeInfo)
}
