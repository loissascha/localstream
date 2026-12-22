package app

import "github.com/loissascha/goi"

func (a *App) drawMainAreaContent(ui *goi.UI) {
	switch a.menuSelected {
	case 0:
		ui.Label("Home")
	case 1:
		a.drawShows(ui)
	case 2:
		a.drawMovies(ui)
	case 3:
		ui.Label("Collections")
	}
}
