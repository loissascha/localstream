package app

import (
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type AppContext struct {
	LClient    *localstream.Localstream
	Config     *config.Config
	ImageCache *cache.ImageCache
}
