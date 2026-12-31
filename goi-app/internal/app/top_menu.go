package app

import (
	"context"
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
		items := []struct{ label, target string }{
			{"Home", path.Home}, {"Shows", path.Shows}, {"Movies", path.Movies}, {"Collections", path.Collections},
		}
		current := a.router.Path()
		cols := u.Columns(len(items))
		for i, item := range items {
			style := u.GhostButton()
			if current == item.target {
				style = u.PrimaryButton()
			}
			if cols[i].Button("nav-"+item.label, item.label, style) {
				a.SwitchPage(item.target)
			}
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
						a.apx.Config.SetActiveProfile(context.Background(), "")
						a.SwitchPage(path.ProfileSelection)
					}},
					{Label: "Change Server", Action: func() {
						a.apx.Config.SetActiveServer(context.Background(), uuid.Nil())
						a.SwitchPage(path.ServerSelection)
					}},
				},
			},
		})
	})
}
