package app

import "github.com/loissascha/goi"

type homeState struct {
}

func (a *App) drawHome(u *goi.UI) {
	state, _ := a.router.State().(*homeState)
	if state == nil {
		state = &homeState{}
		a.router.SetState(state)
	}
}
