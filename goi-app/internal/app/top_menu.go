package app

import (
	"context"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/assets"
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
		// switch a.page {
		// case PageMainArea:
		u.Tabs("main_menu_tabs", []string{"Home", "Shows", "Movies", "Collections"}, &a.menuSelected)
		// default:
		// 	if u.Button("main_menu_back", "Back") {
		// 		a.page = PageMainArea
		// 	}
		// }
	})
	u[2].Box(goi.BoxStyle{
		FitContent:      true,
		HorizontalAlign: goi.AlignRight,
		VerticalAlign:   goi.AlignTop,
	}, func(u *goi.UI) {
		if u.Button("change_server", "Change Server", u.DangerButton()) {
			a.config.SetActiveServer(context.Background(), uuid.Nil())
		}
	})
}
