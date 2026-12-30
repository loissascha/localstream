package app

import (
	"context"
	"fmt"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func (a *App) updateServerProfileSelection() {
	if a.goToServerSelectionIfNoActiveServer() {
		return
	}

	activeProfile := a.config.ActiveProfile()
	if activeProfile != "" {
		a.router.Push(path.Home)
		return
	}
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

			if len(pr) == 0 {
				u.Label("No profiles yet. Create one!")
			}
			for _, p := range pr {
				if u.Button(fmt.Sprintf("prfile_%d", p.ID), fmt.Sprintf("%s", p.Username), u.PrimaryButton()) {
					a.config.SetActiveProfile(context.Background(), p.Username)
					a.router.Push(path.Home)
				}
			}

			u.Separator()

			if u.Button("add_profile_button", "Add Profile", u.GhostButton()) {
				a.router.Push(path.ProfileCreation)
			}

			if u.Button("change_server", "Change Server", u.DangerButton()) {
				a.config.SetActiveServer(context.Background(), uuid.Nil())
				a.router.Push(path.ServerSelection)
			}
		})
	})
}
