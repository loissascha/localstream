package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type serverSelection struct {
	addingNewServer           bool
	addingNewServerProcessing bool
	addingNewServerAddress    string
	addingNewServerError      string
}

func (a *App) drawServerSelection(ui *goi.UI) {

	ui.Center(400, func(ui *goi.UI) {
		if len(a.config.Servers()) == 0 {
			ui.Label("No Servers configured")
		} else {
			ui.GroupBox("Select Server", func(ui *goi.UI) {
				for _, server := range a.config.Servers() {
					if ui.Button(fmt.Sprintf("server_sel_%s", server.ID), fmt.Sprintf("%s", server.Address)) {
						ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
						err := a.config.SetActiveServer(ctx, server.ID)
						if err != nil {
							fmt.Println("err:", err)
						}
						a.page = PageProfileSelection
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
	})
}

func (a *App) drawAddServer(u *goi.UI) {
	u.TextField("new_server_address", "http://ip:port/", &a.addingNewServerAddress)

	cols := u.Columns(2)

	addLabel := "+ Add"
	if a.addingNewServerProcessing {
		addLabel = "Please wait..."
	}
	if cols[0].Button("add_server", addLabel, goi.ButtonStyle{
		Background:        goi.Solid(u.Theme.Accent),
		HoverBackground:   goi.Solid(u.Theme.Accent),
		PressedBackground: goi.Solid(u.Theme.Background),
	}) {
		if !a.addingNewServerProcessing {
			a.addServerButtonPressed()
		}
	}
	if cols[1].Button("cancel_add_server", "Cancel", goi.ButtonStyle{
		Background:        goi.Solid(u.Theme.Danger),
		HoverBackground:   goi.Solid(u.Theme.Danger),
		PressedBackground: goi.Solid(u.Theme.Background),
	}) {
		a.addingNewServer = false
	}

	if a.addingNewServerError != "" {
		u.Label(a.addingNewServerError, goi.LabelStyle{
			Text: u.Theme.Danger,
		})
	}
}

func (a *App) addServerButtonPressed() {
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

	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
	err = a.config.AddServer(ctx, a.addingNewServerAddress)
	if err != nil {
		a.addingNewServerError = err.Error()
		return
	}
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
