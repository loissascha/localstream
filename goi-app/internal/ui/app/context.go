package app

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui"
)

type AppContext struct {
	ui.App
	LClient    *localstream.Localstream
	Config     *config.Config
	ImageCache *cache.ImageCache
	Waker      goi.Waker
}
