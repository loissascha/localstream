package app

import (
	"context"
	"slices"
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
		labels := []string{"Home", "Shows", "Movies", "Collections"}
		paths := []string{PathHome, PathShows, PathMovies, PathCollections}

		selected := slices.Index(paths, a.router.Path())
		if _, ok := a.router.Match(PathCollections + "/:id"); ok {
			selected = slices.Index(paths, PathCollections)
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
		if u.Button("change_server", "Change Server", u.DangerButton()) {
			a.config.SetActiveServer(context.Background(), uuid.Nil())
		}
	})
}
