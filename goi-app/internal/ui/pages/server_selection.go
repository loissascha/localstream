package pages

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type ServerSelection struct {
	lifecycle
	*app.AppContext
	addingNewServer           bool
	addingNewServerProcessing bool
	addingNewServerAddress    string
	addingNewServerError      string
}

func (a *ServerSelection) Run(ui *goi.UI) {
	if len(a.Config.Servers()) == 0 {
		ui.Label("No Servers configured")
	} else {
		ui.GroupBox("Select Server", func(ui *goi.UI) {
			for _, server := range a.Config.Servers() {
				if ui.Button(fmt.Sprintf("server_sel_%s", server.ID), fmt.Sprintf("%s", server.Address)) {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					err := a.Config.SetActiveServer(ctx, server.ID)
					cancel()
					if err != nil {
						fmt.Println("err:", err)
					} else {
						a.SwitchPage(path.ProfileSelection)
					}
				}
			}
		})
	}

	if a.addingNewServer {
		ui.GroupBox("Add New Server", func(u *goi.UI) {
			a.drawAddServer(u)
		})
	} else {
		if ui.Button("add_server_button", "+ Add New Button") {
			a.addingNewServer = true
		}
	}
}

func (a *ServerSelection) drawAddServer(u *goi.UI) {
	u.TextField("new_server_address", "http://ip:port/", &a.addingNewServerAddress)

	cols := u.Columns(2)

	addLabel := "+ Add"
	if a.addingNewServerProcessing {
		addLabel = "Please wait..."
	}
	if cols[0].Button("add_server", addLabel, u.PrimaryButton()) {
		if !a.addingNewServerProcessing {
			a.addServerButtonPressed()
		}
	}
	if cols[1].Button("cancel_add_server", "Cancel", u.DangerButton()) {
		a.addingNewServer = false
	}

	if a.addingNewServerError != "" {
		u.Label(a.addingNewServerError, goi.LabelStyle{
			Text: u.Theme.Danger,
		})
	}
}

func (a *ServerSelection) addServerButtonPressed() {
	a.addingNewServerProcessing = true
	defer func() {
		a.addingNewServerProcessing = false
	}()
	err := validateNewServerAddress(a.addingNewServerAddress)
	if err != nil {
		a.addingNewServerError = err.Error()
		return
	}
	a.addingNewServerError = ""
	a.addingNewServerAddress = strings.TrimRight(a.addingNewServerAddress, "/")

	l := localstream.NewLocalstream(a.addingNewServerAddress)
	err = l.Health()
	if err != nil {
		a.addingNewServerError = err.Error()
		return
	}
	a.addingNewServerError = ""

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = a.Config.AddServer(ctx, a.addingNewServerAddress)
	if err != nil {
		a.addingNewServerError = err.Error()
		return
	}
	a.SwitchPage(path.ProfileSelection)
}

func validateNewServerAddress(a string) error {
	a = strings.TrimSpace(a)
	if a == "" {
		return fmt.Errorf("Address empty")
	}
	if !strings.HasPrefix(a, "http://") && !strings.HasPrefix(a, "https://") {
		return fmt.Errorf("Missing prefix 'http://' or 'https://'")
	}

	return nil
}
