package main

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/assets"
	"github.com/loissascha/localstream/goi-app/internal/app"
	"github.com/loissascha/localstream/goi-app/internal/config"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	nav := goi.NewRouter("/")
	app := app.NewApp(config, nav)

	theme := goi.Dark()
	theme.Background = goi.Color{
		R: 29,
		G: 29,
		B: 29,
		A: 255,
	}
	theme.Surface = goi.Color{
		R: 43,
		G: 43,
		B: 43,
		A: 255,
	}
	theme.Accent = goi.Color{
		R: 13,
		G: 222,
		B: 114,
		A: 255,
	}
	theme.Hover = goi.Color{R: 62, G: 62, B: 62, A: 255}
	theme.Text = goi.Color{R: 245, G: 245, B: 245, A: 255}
	theme.Muted = goi.Color{R: 180, G: 180, B: 180, A: 255}
	theme.Padding = 0

	a := goi.NewApp(goi.AppOptions{
		ID:                    "localstream.io",
		Name:                  "Localstream",
		QuitOnLastWindowClose: true,
		Icon:                  assets.LogoImage,
	})

	a.OpenWindow(goi.Options{
		Title:    "Localstream",
		AppID:    "localstream.io",
		Theme:    &theme,
		Width:    1800,
		Height:   1200,
		Icon:     assets.LogoImage,
		Renderer: "auto",
		Router:   nav,
		OnDemand: true,
	}, app.Run)

	err = a.Run()
	if err != nil {
		panic(err)
	}
}
