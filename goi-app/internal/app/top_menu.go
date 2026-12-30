package app

import (
	"context"
	"fmt"
	"slices"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/assets"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

func (a *App) drawTopMenu(ui *goi.UI) {
	prev := ui.Theme.Gap
	ui.Theme.Gap = 35
	u := ui.Split(goi.Flex(1), goi.Fixed(600), goi.Flex(1))
	ui.Theme.Gap = prev

	u[0].IconLabel(assets.LogoIcon, "ocalstream", goi.LabelStyle{
		IconSize: 48,
		IconGap:  2,
	})

	u[1].Box(goi.BoxStyle{
		ContentWidth:    600,
		HorizontalAlign: goi.AlignCenter,
		VerticalAlign:   goi.AlignBottom,
	}, func(u *goi.UI) {
		labels := []string{"Home", "Shows", "Movies", "Collections"}
		paths := []string{path.Home, path.Shows, path.Movies, path.Collections}

		selected := slices.Index(paths, a.router.Path())
		if _, ok := a.router.Match(path.Collections + "/:id"); ok {
			selected = slices.Index(paths, path.Collections)
		}
		if selected < 0 {
			selected = 0
		}
		if u.Tabs("main_menu_tabs", labels, &selected) {
			a.router.Push(paths[selected])
		}
	})
	u[2].Box(goi.BoxStyle{
		FitContent:      true,
		HorizontalAlign: goi.AlignRight,
		VerticalAlign:   goi.AlignTop,
	}, func(u *goi.UI) {
		u.MenuBar("change_server", []goi.MenuItem{
			{
				Label: "Settings",
				Submenu: []goi.MenuItem{
					{Label: "Change Profile", Action: func() {
						fmt.Println("Change Profile clicked!")
						a.config.SetActiveProfile(context.Background(), "")
						// TODO: some stuff needs to be reset when profiles are switched
					}},
					{Label: "Change Server", Action: func() {
						fmt.Println("Change Server clicked!")
						a.config.SetActiveServer(context.Background(), uuid.Nil())
					}},
				},
			},
		})
	})
}
