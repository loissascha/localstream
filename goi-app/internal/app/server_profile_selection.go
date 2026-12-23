package app

import (
	"context"
	"fmt"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type profileSelection struct {
	selectedProfile *localstream.ProfileResponse
}

func (a *App) drawServerProfileSelection(u *goi.UI) {
	u.Center(400, func(u *goi.UI) {
		u.Panel(goi.PanelStyle{
			Padding: u.Theme.Padding,
			Radius:  u.Theme.Radius,
		}, func(u *goi.UI) {
			u.Label("Choose Profile")

			pr, loading := a.lclient.Profiles()
			if loading {
				u.Label("Loading profiles...")
				return
			}

			for _, p := range pr {
				if u.Button(fmt.Sprintf("prfile_%d", p.ID), fmt.Sprintf("%s", p.Username), u.PrimaryButton()) {
					a.selectedProfile = &p
					a.config.SetActiveProfile(context.Background(), p.Username)
					a.router.Push("/home")
				}
			}

			if u.Button("change_server", "Change Server", u.DangerButton()) {
				a.config.SetActiveServer(context.Background(), uuid.Nil())
			}
		})
	})
}
