package app

import "github.com/loissascha/goi"

// Theme returns the Localstream palette with Goi's standard control dimensions.
func Theme() goi.Theme {
	gray := func(v uint8) goi.Color {
		return goi.Color{R: v, G: v, B: v, A: 255}
	}
	t := goi.Dark()
	t.Padding = 0
	t.Background = gray(23)
	t.Surface = gray(43)
	t.Panel = t.Surface
	t.Raised = gray(50)
	t.Sunken = gray(22)
	t.Overlay = gray(38)
	t.Sidebar = t.Background
	t.Header = t.Background
	t.Hover = gray(62)
	t.Border = gray(96)
	t.Divider = gray(55)

	t.Text = gray(245)
	t.Muted = gray(180)
	t.Disabled = gray(132)
	t.Accent = goi.Color{R: 13, G: 222, B: 114, A: 255}
	t.OnAccent = gray(18)
	t.Focus = t.Accent
	t.Selection = t.Accent
	t.Selection.A = 65
	t.OnSelection = t.Text
	t.Success = t.Accent
	t.Warning = goi.Color{R: 255, G: 193, B: 77, A: 255}
	t.Danger = goi.Color{R: 255, G: 107, B: 107, A: 255}
	return t
}
