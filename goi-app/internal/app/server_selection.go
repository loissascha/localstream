package app

import (
	"context"
	"fmt"
	"time"

	"github.com/loissascha/goi"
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
