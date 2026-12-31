package app

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/goi/icons"
	"github.com/loissascha/localstream/goi-app/internal/cache"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui"
)

type AppContext struct {
	ui.App
	Icons      *icons.Set
	LClient    *localstream.Localstream
	Config     *config.Config
	ImageCache *cache.ImageCache
	Waker      goi.Waker
}

func (ctx *AppContext) Icon(u *goi.UI, name icons.Name, size int) *goi.Icon {
	return ctx.Icons.Preview(icons.Request{Name: name, Size: size, Scale: u.Scale()}, u.Waker()).Icon
}
