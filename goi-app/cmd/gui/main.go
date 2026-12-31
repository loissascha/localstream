package main

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/assets"
	"github.com/loissascha/localstream/goi-app/internal/app"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	nav := goi.NewRouter(path.Home)
	theme := app.Theme()
	app := app.NewApp(config, nav)
	defer app.Close()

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
