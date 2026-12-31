package app

import "github.com/loissascha/goi"

type layout int

const (
	setup layout = iota
	mainLayout
	fullscreen
)

func (a *App) drawLayout(u *goi.UI, kind layout, content func(*goi.UI)) {
	u.Theme.Padding = 16
	switch kind {
	case setup:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			u.Center(400, func(u *goi.UI) {
				u.Panel(goi.PanelStyle{Padding: u.Theme.Padding, Radius: u.Theme.Radius}, content)
			})
		})
	case mainLayout:
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawTopMenu(u)
			if a.router.State() == a.active {
				content(u)
			}
		})
	case fullscreen:
		content(u)
	}
}

func Padding(u *goi.UI, padding float32, layout func(*goi.UI)) {
	u.Panel(goi.PanelStyle{Background: goi.Solid(goi.Color{}), Padding: padding}, layout)
}
