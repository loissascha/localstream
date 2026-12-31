package pages

import "github.com/loissascha/goi"

// Pages with no transient resources retain their state for the whole visit.
type lifecycle struct{}

func (lifecycle) OnEnter() {}
func (lifecycle) OnLeave() {}

func drawAlphabet(u *goi.UI, offset *float32) {
	u.ScrollArea("alphabet_scroll", u.AvailableHeight(), offset, func(u *goi.UI) {
		u.Theme.Height = 15
		u.Theme.Gap = 4
		contentHeight := 26*u.Theme.Height + 25*u.Theme.Gap
		u.Space(max(0, (u.AvailableHeight()-contentHeight)/2))
		for letter := 'A'; letter <= 'Z'; letter++ {
			u.Button(string(letter), string(letter), u.GhostButton())
		}
	}, goi.ScrollbarStyle{Hidden: true})
}
