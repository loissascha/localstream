package app

import "github.com/loissascha/goi"

func (a *App) drawMainAreaContent(ui *goi.UI) {
	switch a.menuSelected {
	case 0:
		ui.Label("Home")
		a.drawShows(ui)
	case 1:
		ui.Label("Shows")
		a.drawShows(ui)
	case 2:
		ui.Label("Movies")
	case 3:
		ui.Label("Collections")
	}
}
