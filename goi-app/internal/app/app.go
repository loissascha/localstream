package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type App struct {
	config *config.Config
	serverSelection
}

func NewApp(c *config.Config) *App {
	return &App{
		config: c,
	}
}

func (a *App) Draw(ui *goi.UI) {
	activeServer := a.config.ActiveServer()

	// draw server selection
	if activeServer == nil {
		a.drawServerSelection(ui)
	}

	ui.Label("Server is not nil")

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
