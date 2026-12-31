package app

import (
	"context"
	"uuid"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/icons"
	"github.com/loissascha/localstream/goi-app/assets"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

var destinations = []struct {
	label, target string
	icon          icons.Name
}{
	{"Home", path.Home, icons.Home},
	{"Shows", path.Shows, icons.Video},
	{"Movies", path.Movies, icons.Videos},
	{"Collections", path.Collections, icons.Grid},
}

const (
	headerHeight    = 48
	bottomBarHeight = 56
)

func (a *App) drawHeader(u *goi.UI, mode menuMode) {
	var cols []*goi.UI
	switch mode {
	case phone:
		cols = u.Split(goi.Flex(1), goi.Fixed(headerHeight))
	case compact:
		cols = u.Split(goi.Fixed(headerHeight), goi.Flex(1), goi.Fixed(headerHeight))
	case wide:
		cols = u.Split(goi.Flex(1), goi.Fixed(600), goi.Flex(1))
	}
	if mode == compact {
		cols[0].IconLabel(assets.LogoIcon, "", goi.LabelStyle{Height: headerHeight, IconSize: 36, Align: goi.AlignCenter})
	} else {
		cols[0].IconLabel(assets.LogoIcon, "ocalstream", goi.LabelStyle{Height: headerHeight, IconSize: 40, IconGap: 2})
	}
	if mode != phone {
		a.drawNavigation(cols[1], mode)
	}
	cols[len(cols)-1].Box(goi.BoxStyle{ContentWidth: headerHeight, HorizontalAlign: goi.AlignRight}, a.drawSettings)
}

func (a *App) drawSettings(u *goi.UI) {
	style := u.GhostButton()
	style.Height, style.IconSize = headerHeight, 24
	if u.IconButton("settings", a.apx.Icon(u, icons.Settings, 24), "", style) {
		a.settingsOpen = !a.settingsOpen
	}
	u.Describe("settings", goi.Accessible{Name: "Settings"})
	if !a.settingsOpen {
		u.Tooltip("settings", "Settings")
	}
	u.Popover("settings", &a.settingsOpen, func(u *goi.UI) {
		action := u.GhostButton()
		action.Height = 48
		if u.Button("change-profile", "Change Profile", action) {
			a.settingsOpen = false
			a.apx.Config.SetActiveProfile(context.Background(), "")
			a.SwitchPage(path.ProfileSelection)
		}
		if u.Button("change-server", "Change Server", action) {
			a.settingsOpen = false
			a.apx.Config.SetActiveServer(context.Background(), uuid.Nil())
			a.SwitchPage(path.ServerSelection)
		}
	}, goi.PopoverOptions{Width: 200, Height: 116 + u.Theme.Gap, Padding: 10})
}

func (a *App) drawNavigation(u *goi.UI, mode menuMode) {
	current := a.router.Path()
	// GOI restores each visit's focus at frame start. Only carry focus across
	// a menu activation, leaving subsequent input and history navigation alone.
	restoreFocus := a.pendingMenuFocus == current
	a.pendingMenuFocus = ""
	if mode != wide {
		u.Theme.Gap = 4
	}
	cols := u.Columns(len(destinations))
	for i, d := range destinations {
		id := "nav-" + d.label
		style := u.GhostButton()
		selected := current == d.target
		if selected {
			style = u.PrimaryButton()
		}
		var pressed bool
		if mode == phone {
			// One full-height touch target covers both the icon and its caption.
			style.Height = bottomBarHeight
			ink := u.Theme.Text
			if selected {
				ink = u.Theme.OnAccent
			}
			cols[i].Stack(bottomBarHeight, func(cell *goi.UI) {
				pressed = cell.Button(id, "", style)
				cell.Describe(id, goi.Accessible{Name: d.label})
			}, func(cell *goi.UI) {
				cell.Theme.Gap = 3
				cell.Space(7)
				cell.Icon(a.apx.Icon(cell, d.icon, 22), 22, goi.IconStyle{Align: goi.AlignCenter, Tint: ink})
				label := d.label
				if label == "Collections" && cell.AvailableWidth() < 70 {
					label = "Lists"
				}
				cell.Label(label, goi.LabelStyle{Align: goi.AlignCenter, Height: 17, FontSize: 12, Text: ink})
			})
		} else {
			style.Height = headerHeight
			if mode == compact {
				style.Padding = 4
				style.FontSize = 15
			}
			pressed = cols[i].Button(id, d.label, style)
		}
		if selected && restoreFocus {
			u.Focus(id)
		}
		if pressed && !selected && a.SwitchPage(d.target) == nil {
			a.pendingMenuFocus = d.target
		}
	}
}
