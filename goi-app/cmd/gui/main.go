package main

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/app"
	"github.com/loissascha/localstream/goi-app/internal/config"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	app := app.NewApp(config)

	theme := goi.Light()
	if goi.PrefersDark() {
		theme = goi.Dark()
	}

	a := goi.NewApp(goi.AppOptions{
		ID:                    "localstream.io",
		Name:                  "Localstream",
		QuitOnLastWindowClose: true,
	})

	a.OpenWindow(goi.Options{
		Title:  "Localstream",
		AppID:  "localstream.io",
		Theme:  &theme,
		Width:  1800,
		Height: 1200,
	}, app.Draw)

	err = a.Run()
	if err != nil {
		panic(err)
	}
}
