package app

import (
	"context"
	"fmt"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

func (a *App) updateServerProfileSelection() {
	if a.goToServerSelectionIfNoActiveServer() {
		return
	}

	activeProfile := a.config.ActiveProfile()
	if activeProfile != "" {
		a.router.Push(PathHome)
		return
	}
}

func (a *App) drawServerProfileSelection(u *goi.UI, waker goi.Waker) {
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
					if a.lclient == nil {
						activeServer := a.config.ActiveServer()
						a.lclient = localstream.NewLocalstream(activeServer.Address)
						a.lclient.OnLibraryChanged = waker.RequestRedraw
						err := a.lclient.Login(p.Username)
						if err != nil {
							panic(err)
						}
					}
					a.router.Push(PathHome)
				}
			}

			u.Separator()

			if u.Button("add_profile_button", "Add Profile", u.GhostButton()) {
				a.router.Push(PathProfileCreation)
			}

			if u.Button("change_server", "Change Server", u.DangerButton()) {
				a.config.SetActiveServer(context.Background(), uuid.Nil())
				a.router.Push(PathServerSelection)
			}
		})
	})
}
