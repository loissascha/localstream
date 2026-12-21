package main

import (
	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/app"
)

func main() {
	app := app.NewApp()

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
		Title: "Localstream",
		AppID: "localstream.io",
		Theme: &theme,
	}, app.Draw)

	err := a.Run()
	if err != nil {
		panic(err)
	}
}
