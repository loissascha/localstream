package pages

import (
	"context"
	"fmt"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type ProfileSelection struct {
	lifecycle
	*app.AppContext
}

func (a *ProfileSelection) Run(u *goi.UI) {
	u.Label("Choose Profile")

	pr, loading, err := a.LClient.Profiles()
	switch {
	case err != nil:
		u.Label(err.Error())
		if u.Button("retry-profiles", "Retry") {
			a.LClient.RetryProfiles()
			u.RequestRedraw()
		}
	case loading:
		u.Label("Loading profiles...")
	case len(pr) == 0:
		u.Label("No profiles yet. Create one!")
	}
	for _, p := range pr {
		if u.Button(fmt.Sprintf("profile_%d", p.ID), p.Username, u.PrimaryButton()) {
			a.Config.SetActiveProfile(context.Background(), p.Username)
			a.SwitchPage(path.Home)
		}
	}

	u.Separator()

	if !loading && err == nil && u.Button("add_profile_button", "Add Profile", u.GhostButton()) {
		a.SwitchPage(path.ProfileCreation)
	}

	if u.Button("change_server", "Change Server", u.DangerButton()) {
		a.Config.SetActiveServer(context.Background(), uuid.Nil())
		a.SwitchPage(path.ServerSelection)
	}
}
