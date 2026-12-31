package pages

import (
	"context"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type ProfileCreation struct {
	lifecycle
	*app.AppContext
	profileName string
	err         error
}

func (a *ProfileCreation) Run(u *goi.UI) {
	u.Label("Create Profile")

	if u.Form("new-profile-form", func(u *goi.UI) {
		u.TextField("profile-name", "Profile Name", &a.profileName)
		u.SubmitButton("submit-profile", "Create", u.PrimaryButton())
		if u.Button("clear", "Clear", u.OutlineButton()) {
			a.profileName = ""
		}
	}) {
		if a.profileName != "" {
			err := a.LClient.Register(a.profileName)
			if err != nil {
				a.err = err
				return
			}
			a.Config.SetActiveProfile(context.Background(), a.profileName)
			a.SwitchPage(path.Home)
		}
	}

	if a.err != nil {
		u.Label(a.err.Error())
	}
	u.Separator()
	if u.Button("back-button", "Back", u.DangerButton()) {
		a.SwitchPage(path.ProfileSelection)
	}
}
