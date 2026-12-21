package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/config"
)

type App struct {
	config *config.Config

	addingNewServer        bool
	addingNewServerAddress string
}

func NewApp(c *config.Config) *App {
	return &App{
		config: c,
	}
}

func (a *App) Draw(ui *goi.UI) {
	activeServer := a.config.ActiveServer()

	if activeServer == nil {
		if len(a.config.Servers()) == 0 {
			ui.Label("No Servers configured")
		}
		for _, server := range a.config.Servers() {
			ui.Label(fmt.Sprintf("%s", server.Address))
		}

		if a.addingNewServer {
			ui.GroupBox("Add New Server", func(u *goi.UI) {
				u.TextField("new_server_address", "http://ip:port/", &a.addingNewServerAddress)
				if u.Button("add_server", "+ Add") {

				}
			})
		} else {
			if ui.Button("add_server_button", "+ Add New Button") {
				a.addingNewServer = true
			}
		}
		return
	}

	ui.Label("Server is not nil")

}
