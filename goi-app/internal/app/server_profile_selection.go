package app

import (
	"context"
	"uuid"

	"github.com/loissascha/goi"
)

func (a *App) drawServerProfileSelection(u *goi.UI) {
	u.Center(400, func(u *goi.UI) {
		u.Panel(goi.PanelStyle{}, func(u *goi.UI) {
			u.Label("Choose Profile")

			if u.Button("change_server", "Change Server") {
				a.config.SetActiveServer(context.Background(), uuid.Nil())
				a.lclient = nil
			}
		})
	})
}
