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
	addingNewServer        bool
	addingNewServerAddress string
	addingNewServerError   string
}

func (a *App) drawServerSelection(ui *goi.UI) {
	if len(a.config.Servers()) == 0 {
		ui.Label("No Servers configured")
	}
	for _, server := range a.config.Servers() {
		if ui.Button(fmt.Sprintf("server_sel_%s", server.ID), fmt.Sprintf("%s", server.Address)) {
			ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
			err := a.config.SetActiveServer(ctx, server.ID)
			if err != nil {
				fmt.Println("err:", err)
			}
		}
	}

	if a.addingNewServer {
		ui.GroupBox("Add New Server", func(u *goi.UI) {
			u.TextField("new_server_address", "http://ip:port/", &a.addingNewServerAddress)
			if u.Button("add_server", "+ Add") {
				a.addServerButtonPressed()
			}

			if a.addingNewServerError != "" {
				u.Label(a.addingNewServerError, goi.LabelStyle{
					Text: ui.Theme.Danger,
				})
			}
		})
	} else {
		if ui.Button("add_server_button", "+ Add New Button") {
			a.addingNewServer = true
		}
	}
	return

}

func (a *App) addServerButtonPressed() {
	err := validateNewServerAddress(a.addingNewServerAddress)
	if err != nil {
		a.addingNewServerError = err.Error()
		return
	}
	a.addingNewServerError = ""
	a.addingNewServerAddress = strings.TrimRight(a.addingNewServerAddress, "/")

	l := localstream.NewClient(a.addingNewServerAddress)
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
