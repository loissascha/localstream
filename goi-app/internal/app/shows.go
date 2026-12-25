package app

import (
	"fmt"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
)

type showDetailsState struct {
	seasons           []localstream.SeasonInfo
	episodes          []localstream.EpisodeInfo
	selectedSeason    int
	episodeCollection []goi.CollectionItem
	selectedEpisode   goi.Selection
}

func (a *App) buildEpisodeCollection(episodes []localstream.EpisodeInfo) []goi.CollectionItem {
	items := make([]goi.CollectionItem, 0, len(episodes))
	for _, e := range episodes {
		items = append(items, goi.CollectionItem{
			ID:    e.ID,
			Label: fmt.Sprintf("E%d: %s", e.Number, e.Name),
		})
	}
	return items
}

func (a *App) drawShowDetails(u *goi.UI, showId string) {
	show := a.lclient.Show(showId)
	if show == nil {
		u.Label("Show does not exist")
		return
	}

	state, _ := a.router.State().(*showDetailsState)
	if state == nil {
		seasonsResponse, err := a.lclient.Seasons(showId)
		if err != nil {
			u.Label(err.Error())
			return
		}
		state = &showDetailsState{
			seasons:        seasonsResponse.Seasons,
			episodes:       []localstream.EpisodeInfo{},
			selectedSeason: 0,
		}
		if len(state.seasons) > 0 {
			episodeResponse, err := a.lclient.Episodes(state.seasons[0].ID)
			if err != nil {
				u.Label(err.Error())
				return
			}
			state.episodes = episodeResponse.Episodes
			state.episodeCollection = a.buildEpisodeCollection(state.episodes)
		}
		a.router.SetState(state)
	}

	u.Label(show.Name)
	u.Label(show.Description)

	seasonList := []string{}
	for _, season := range state.seasons {
		seasonList = append(seasonList, fmt.Sprintf("Season %d", season.Number))
	}

	if u.Tabs("show_seasons", seasonList, &state.selectedSeason) {
		fmt.Println("season switched")
		newEpisodes, err := a.lclient.Episodes(state.seasons[state.selectedSeason].ID)
		if err != nil {
			fmt.Println("err", err)
			state.episodes = []localstream.EpisodeInfo{}
			return
		}
		state.episodes = newEpisodes.Episodes
		state.episodeCollection = a.buildEpisodeCollection(state.episodes)
	}

	if state.episodes == nil || state.episodeCollection == nil {
		return
	}

	result := drawGrid(u, state.episodeCollection, &state.selectedEpisode, func(u *goi.UI, cc goi.CollectionCell) {
		var episode localstream.EpisodeInfo
		for _, e := range state.episodes {
			if e.ID == cc.Item.ID {
				episode = e
				break
			}
		}
		if episode.MediumImageUrl != "" {
			image := a.imageCache.GetCachedWebImage(episode.MediumImageUrl)
			u.ImageRatio(image, 3.0/2, goi.ImageContain)
		}
		if episode.Watchstate.Position > 0 {
			u.Progress(float32(episode.Watchstate.Percentage) / 100)
		}
		u.Label(cc.Item.Label, goi.LabelStyle{
			Align:  goi.AlignCenter,
			Wrap:   true,
			Height: 22,
		})
	})

	if result.Activated != "" {
		fmt.Println("Open episode", result.Activated)
	}
}

func (a *App) buildShowsCollection(shows []*localstream.ShowInfo, revision uint64) {
	items := make([]goi.CollectionItem, 0, len(shows))
	for _, show := range shows {
		items = append(items, goi.CollectionItem{
			ID:    show.ID,
			Label: show.Name,
		})
	}
	a.showCollection = items
	a.showCollectionRevision = revision
}

func (a *App) drawShows(u *goi.UI) {
	shows, revision := a.lclient.Shows()
	if revision != a.showCollectionRevision {
		a.buildShowsCollection(shows, revision)
	}

	result := drawGrid(u, a.showCollection, &a.selectedShowElement, func(u *goi.UI, cc goi.CollectionCell) {
		u.Theme.Gap = 0
		show := a.lclient.Show(cc.Item.ID)
		if show != nil {
			if show.MediumImageUrl != "" {
				image := a.imageCache.GetCachedWebImage(show.MediumImageUrl)
				u.ImageRatio(image, 2.0/3, goi.ImageContain)
			}
		}
		u.Label(cc.Item.Label, goi.LabelStyle{
			Align:  goi.AlignCenter,
			Wrap:   true,
			Height: 22,
		})
	})

	if result.Activated != "" {
		a.openShowID(result.Activated)
	}
	// if result.Changed {
	// 	fmt.Println("result.Changed")
	// }
}

func (a *App) openShowID(id string) {
	show := a.lclient.Show(id)
	if show != nil {
		a.router.Push(fmt.Sprintf("%s/%s", PathShows, id))
	}
}
