package pages

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
)

type showDetailsState struct {
	seasons           []localstream.SeasonInfo
	episodes          []localstream.EpisodeInfo
	selectedSeason    int
	episodeCollection []goi.CollectionItem
	selectedEpisode   goi.Selection
}

func buildEpisodeCollection(episodes []localstream.EpisodeInfo) []goi.CollectionItem {
	items := make([]goi.CollectionItem, 0, len(episodes))
	for _, e := range episodes {
		items = append(items, goi.CollectionItem{
			ID:    e.ID,
			Label: fmt.Sprintf("E%d: %s", e.Number, e.Name),
		})
	}
	return items
}

type ShowDetails struct {
	lifecycle
	*app.AppContext
	ID     string
	state  *showDetailsState
	show   *localstream.ShowInfo
	season int
}

func (a *ShowDetails) Run(u *goi.UI) {
	show := a.LClient.Show(a.ID)
	if show == nil {
		if a.show == nil {
			info, err := a.LClient.ShowDetails(a.ID)
			if err != nil {
				u.Label(err.Error())
				return
			}
			a.show = &info
		}
		show = a.show
	}

	state := a.state
	if state == nil {
		seasonsResponse, err := a.LClient.Seasons(a.ID)
		if err != nil {
			u.Label(err.Error())
			return
		}
		state = &showDetailsState{
			seasons:        seasonsResponse.Seasons,
			episodes:       []localstream.EpisodeInfo{},
			selectedSeason: a.season,
		}
		if len(state.seasons) > 0 {
			state.selectedSeason = min(state.selectedSeason, len(state.seasons)-1)
			episodeResponse, err := a.LClient.Episodes(state.seasons[state.selectedSeason].ID)
			if err != nil {
				u.Label(err.Error())
				return
			}
			state.episodes = episodeResponse.Episodes
			state.episodeCollection = buildEpisodeCollection(state.episodes)
		}
		a.state = state
	}

	u.Label(show.Name)
	u.Label(show.Description)

	seasonList := []string{}
	for _, season := range state.seasons {
		seasonList = append(seasonList, fmt.Sprintf("Season %d", season.Number))
	}

	if len(seasonList) > 0 && u.Tabs("show_seasons", seasonList, &state.selectedSeason) {

		newEpisodes, err := a.LClient.Episodes(state.seasons[state.selectedSeason].ID)
		if err != nil {
			fmt.Println("err", err)
			state.episodes = []localstream.EpisodeInfo{}
			return
		}
		state.episodes = newEpisodes.Episodes
		state.episodeCollection = buildEpisodeCollection(state.episodes)
	}

	if state.episodes == nil || state.episodeCollection == nil {
		return
	}

	result := ui.DrawGrid(u, "episodes_grid", u.AvailableHeight(), state.episodeCollection, &state.selectedEpisode, func(u *goi.UI, cc goi.CollectionCell) {
		var episode localstream.EpisodeInfo
		for _, e := range state.episodes {
			if e.ID == cc.Item.ID {
				episode = e
				break
			}
		}
		if episode.MediumImageUrl != "" {
			a.DrawWebImage(u, episode.MediumImageUrl, 3.0/2)
		}
		if episode.Watchstate.Position > 0 {
			u.Progress(float32(episode.Watchstate.Percentage) / 100)
		}
		u.Label(cc.Item.Label, ui.GridLabelStyle(u.Height, u.Theme.FontSize, 22, 0))
	})

	if result.Activated != "" {
		for i := range state.episodes {
			episode := &state.episodes[i]
			if episode.ID == result.Activated {
				a.PlayEpisode(show, state.seasons[state.selectedSeason], episode)
				break
			}
		}
	}
}

// Preserve the selected season, but reload episode progress after playback.
func (a *ShowDetails) OnLeave() {
	if a.state != nil {
		a.season = a.state.selectedSeason
		a.state = nil
	}
}
