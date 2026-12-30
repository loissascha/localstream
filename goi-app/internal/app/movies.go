package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type movieState struct {
	someField bool
}

func (a *App) updateMovies() {
	if a.goToServerSelectionIfNoActiveServer() {
		return
	}
	if a.goToProfileSelectionIfNoAtiveProfile() {
		return
	}
}

func (a *App) drawMovies(u *goi.UI) {
	state, _ := a.router.State().(*movieState)
	if state == nil {
		state = &movieState{
			someField: true,
		}

		fmt.Println("creating movie state")
		a.router.SetState(state)
	}

	movies, revision := a.lclient.Movies()

	split := u.Split(goi.Flex(1), goi.Fixed(40))

	id := a.drawPosterGrid(split[0], "movies_grid", &a.movieGrid, len(movies), revision, func(i int) poster {
		movie := movies[i]
		p := poster{id: movie.ID, title: movie.Name, year: movie.Year, url: movie.MediumImageUrl}
		if movie.Position > 0 {
			p.progress = float32(movie.Percentage) / 100
		}
		return p
	})
	if id != "" {
		a.OpenMovieID(id)
	}

	split[1].ScrollArea("alphabet_scroll", split[1].AvailableHeight(), &a.alphabetScroll, func(u *goi.UI) {
		u.Theme.Height = 15
		u.Theme.Gap = 4

		contentHeight := 26*u.Theme.Height + 25*u.Theme.Gap
		padding := max(0, (u.AvailableHeight()-contentHeight)/2)

		u.Space(padding)
		a.drawAlphabetButtons(u)
	}, goi.ScrollbarStyle{
		Hidden: true,
	})
}

func (a *App) drawAlphabetButtons(u *goi.UI) (bool, string) {

	if u.Button("A", "A", u.GhostButton()) {
		return true, "A"
	}
	if u.Button("B", "B", u.GhostButton()) {
		return true, "B"
	}
	if u.Button("C", "C", u.GhostButton()) {
		return true, "C"
	}
	if u.Button("D", "D", u.GhostButton()) {
		return true, "D"
	}
	if u.Button("E", "E", u.GhostButton()) {
		return true, "E"
	}
	if u.Button("F", "F", u.GhostButton()) {
		return true, "F"
	}
	if u.Button("G", "G", u.GhostButton()) {
		return true, "G"
	}
	if u.Button("H", "H", u.GhostButton()) {
		return true, "H"
	}
	if u.Button("I", "I", u.GhostButton()) {
		return true, "I"
	}
	if u.Button("J", "J", u.GhostButton()) {
		return true, "J"
	}
	if u.Button("K", "K", u.GhostButton()) {
		return true, "K"
	}
	if u.Button("L", "L", u.GhostButton()) {
		return true, "L"
	}
	if u.Button("M", "M", u.GhostButton()) {
		return true, "M"
	}
	if u.Button("N", "N", u.GhostButton()) {
		return true, "N"
	}
	if u.Button("O", "O", u.GhostButton()) {
		return true, "O"
	}
	if u.Button("P", "P", u.GhostButton()) {
		return true, "P"
	}
	if u.Button("Q", "Q", u.GhostButton()) {
		return true, "Q"
	}
	if u.Button("R", "R", u.GhostButton()) {
		return true, "R"
	}
	if u.Button("S", "S", u.GhostButton()) {
		return true, "S"
	}
	if u.Button("T", "T", u.GhostButton()) {
		return true, "T"
	}
	if u.Button("U", "U", u.GhostButton()) {
		return true, "U"
	}
	if u.Button("V", "V", u.GhostButton()) {
		return true, "V"
	}
	if u.Button("W", "W", u.GhostButton()) {
		return true, "W"
	}
	if u.Button("X", "X", u.GhostButton()) {
		return true, "X"
	}
	if u.Button("Y", "Y", u.GhostButton()) {
		return true, "Y"
	}
	if u.Button("Z", "Z", u.GhostButton()) {
		return true, "Z"
	}
	return false, ""
}

func (a *App) OpenMovieID(id string) {
	movie := a.lclient.Movie(id)
	if movie != nil {
		a.router.Push(fmt.Sprintf("%s/%s", path.Movies, id))
	}
}
