package app

import "github.com/loissascha/goi"

type layout int

const (
	setup layout = iota
	mainLayout
	fullscreen
)

type menuMode int

const (
	phone menuMode = iota
	compact
	wide
)

func menuForWidth(width float32) menuMode {
	switch {
	case width < 600:
		return phone
	case width < 1000:
		return compact
	default:
		return wide
	}
}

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
		mode := menuForWidth(u.AvailableWidth())
		if mode == phone {
			u.Theme.Padding = 8
		}
		Padding(u, u.Theme.Padding, func(u *goi.UI) {
			a.drawHeader(u, mode)
			if mode == phone {
				rows := u.SplitVertical(goi.Flex(1), goi.Fixed(bottomBarHeight))
				a.drawNavigation(rows[1], mode)
				if a.router.State() == a.active {
					// Keep long detail pages scrollable between the two fixed bars.
					rows[0].ScrollArea("mobile-content", rows[0].AvailableHeight(), &a.active.mobileScroll, content)
				}
			} else if a.router.State() == a.active {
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
