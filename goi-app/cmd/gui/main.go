package main

import (
	"github.com/loissascha/goi"
)

func main() {
	app := goi.NewApp(goi.AppOptions{
		ID:                    "localstream.io",
		Name:                  "Localstream",
		QuitOnLastWindowClose: true,
	})

	theme := goi.Light()
	if goi.PrefersDark() {
		theme = goi.Dark()
	}

	app.OpenWindow(goi.Options{
		Title: "Localstream",
		AppID: "localstream.io",
		Theme: &theme,
	}, func(u *goi.UI) {})

	err := app.Run()
	if err != nil {
		panic(err)
	}
}
