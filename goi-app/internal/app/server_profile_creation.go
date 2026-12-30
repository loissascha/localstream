package app

import "github.com/loissascha/goi"

func (a *App) drawServerProfileCreation(u *goi.UI) {
	u.Center(400, func(u *goi.UI) {
		u.Panel(goi.PanelStyle{
			Padding: u.Theme.Padding,
			Radius:  u.Theme.Radius,
		}, func(u *goi.UI) {
			u.Label("Create Profile")

			u.Separator()
			if u.Button("back-button", "Back", u.DangerButton()) {
				a.router.Push(PathProfileSelection)
			}
		})
	})
}
