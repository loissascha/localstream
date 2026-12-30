package app

import (
	"context"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type createServerProfileState struct {
	profileName string
}

func (a *App) updateServerProfileCreation() {
	if a.goToServerSelectionIfNoActiveServer() {
		return
	}

	activeProfile := a.config.ActiveProfile()
	if activeProfile != "" {
		a.router.Push(path.Home)
		return
	}
}

func (a *App) drawServerProfileCreation(u *goi.UI) {

	state, _ := a.router.State().(*createServerProfileState)
	if state == nil {
		state = &createServerProfileState{
			profileName: "",
		}
		a.router.SetState(state)
	}

	u.Center(400, func(u *goi.UI) {
		u.Panel(goi.PanelStyle{
			Padding: u.Theme.Padding,
			Radius:  u.Theme.Radius,
		}, func(u *goi.UI) {
			u.Label("Create Profile")

			if u.Form("new-profile-form", func(u *goi.UI) {
				u.TextField("profile-name", "Profile Name", &state.profileName)
				u.SubmitButton("submit-profile", "Create", u.PrimaryButton())
				if u.Button("clear", "Clear", u.OutlineButton()) {
					state.profileName = ""
				}
			}) {
				if state.profileName != "" {
					err := a.lclient.Register(state.profileName)
					if err != nil {
						panic(err)
					}
					a.config.SetActiveProfile(context.Background(), state.profileName)
					a.router.Push(path.Home)
				}
			}

			u.Separator()
			if u.Button("back-button", "Back", u.DangerButton()) {
				a.router.Push(path.ProfileSelection)
			}
		})
	})
}
