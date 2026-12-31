package pages

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/loissascha/goi"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui"
	"github.com/loissascha/localstream/goi-app/internal/ui/app"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type collectionGrid struct {
	items     []goi.CollectionItem
	selection goi.Selection
}

type collectionsState struct {
	ready chan struct{}
	err   error

	list          collectionGrid
	previews      map[string][]string
	name          string
	shows         collectionGrid
	movies        collectionGrid
	detailsScroll float32
}

func (s *collectionsState) load(client *localstream.Localstream, id string) error {
	if id == "" {
		result, err := client.Collections()
		if err != nil {
			return err
		}
		s.previews = make(map[string][]string, len(result.Collections))
		for _, c := range result.Collections {
			s.list.items = append(s.list.items, goi.CollectionItem{ID: c.ID, Label: c.Name})
			s.previews[c.ID] = collectionPreview(c)
		}
		slices.SortStableFunc(s.list.items, func(a, b goi.CollectionItem) int {
			return strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label))
		})
		return nil
	}

	result, err := client.Collection(id)
	if err != nil {
		return err
	}
	s.name = result.Collection.Name
	slices.SortStableFunc(result.Shows, func(a, b localstream.ShowInfo) int {
		return cmp.Compare(a.Year, b.Year)
	})
	slices.SortStableFunc(result.Movies, func(a, b localstream.MovieInfo) int {
		return cmp.Compare(a.Year, b.Year)
	})
	for _, show := range result.Shows {
		s.shows.items = append(s.shows.items, goi.CollectionItem{ID: show.ID, Label: show.Name})
	}
	for _, movie := range result.Movies {
		s.movies.items = append(s.movies.items, goi.CollectionItem{ID: movie.ID, Label: movie.Name})
	}
	return nil
}

func collectionPreview(c localstream.CollectionInfo) []string {
	var urls []string
	for _, m := range c.Movies {
		if m.MediumImageUrl != "" {
			urls = append(urls, m.MediumImageUrl)
			if len(urls) == 4 {
				return urls
			}
		}
	}
	for _, show := range c.Shows {
		if show.MediumImageUrl != "" {
			urls = append(urls, show.MediumImageUrl)
			if len(urls) == 4 {
				break
			}
		}
	}
	return urls
}

type Collections struct {
	lifecycle
	*app.AppContext
	ID    string
	state *collectionsState
}

func (a *Collections) Run(u *goi.UI) {
	id, state := a.ID, a.state
	if state == nil {
		state = &collectionsState{ready: make(chan struct{})}
		a.state = state
		client, waker := a.LClient, u.Waker()
		go func() {
			state.err = state.load(client, id)
			close(state.ready)
			waker.RequestRedraw()
		}()
	}
	select {
	case <-state.ready:
	default:
		u.Label("Loading…")
		return
	}
	if state.err != nil {
		u.Label(state.err.Error(), goi.LabelStyle{Text: u.Theme.Danger, Wrap: true})
		if u.Button("retry_collections", "Retry") {
			a.state = nil
			u.RequestRedraw()
		}
		return
	}
	if id != "" {
		u.ScrollArea("collection-details-scroll", u.AvailableHeight(), &state.detailsScroll, func(u *goi.UI) {
			a.drawCollectionDetails(u, state)
		})
		return
	}

	count := len(state.list.items)
	if count == 0 {
		u.Label("No collections yet.")
		return
	}
	title := fmt.Sprintf("%d Collections", count)
	if count == 1 {
		title = "1 Collection"
	}
	u.Label(title, goi.LabelStyle{Align: goi.AlignCenter})
	result := ui.DrawGrid(u, "collections_grid", u.AvailableHeight(), state.list.items, &state.list.selection, func(u *goi.UI, cell goi.CollectionCell) {
		urls := state.previews[cell.Item.ID]
		u.Theme.Gap = 0
		switch len(urls) {
		case 0:
			u.Label("No artwork", goi.LabelStyle{Height: u.AvailableWidth() * 1.5, Align: goi.AlignCenter, Text: u.Theme.Muted})
		case 1:
			a.DrawWebImage(u, urls[0], 2.0/3)
		default:
			if len(urls) == 2 {
				u.Space(u.AvailableWidth() * 0.375)
			}
			cols := u.Columns(2)
			for i, url := range urls {
				a.DrawWebImage(cols[i%2], url, 2.0/3)
			}
			if len(urls) == 2 {
				u.Space(u.AvailableWidth() * 0.375)
			}
		}
		u.Label(cell.Item.Label, ui.GridLabelStyle(u.Height, u.Theme.FontSize, 22, 2))
	})
	if result.Activated != "" {
		a.SwitchPage(path.WithID(path.Collections, result.Activated))
	}
}

func (a *Collections) drawCollectionDetails(u *goi.UI, state *collectionsState) {
	u.Label(state.name, goi.LabelStyle{FontSize: 24, Height: 32, Wrap: true})
	if len(state.shows.items)+len(state.movies.items) == 0 {
		u.Label("This collection is empty.")
		return
	}
	if len(state.shows.items) > 0 {
		u.Label("Shows")
		result := ui.DrawGrid(u, "collection_shows", goi.AutoHeight, state.shows.items, &state.shows.selection, func(u *goi.UI, cell goi.CollectionCell) {
			if show := a.LClient.Show(cell.Item.ID); show != nil {
				a.DrawWebImage(u, show.MediumImageUrl, 2.0/3)
			}
			u.Label(cell.Item.Label, ui.GridLabelStyle(u.Height, u.Theme.FontSize, 22, 2))
		})
		if result.Activated != "" {
			a.SwitchPage(path.WithID(path.Shows, result.Activated))
			return
		}
	}
	if len(state.movies.items) > 0 {
		u.Label("Movies")
		result := ui.DrawGrid(u, "collection_movies", goi.AutoHeight, state.movies.items, &state.movies.selection, func(u *goi.UI, cell goi.CollectionCell) {
			if movie := a.LClient.Movie(cell.Item.ID); movie != nil {
				a.DrawWebImage(u, movie.MediumImageUrl, 2.0/3)
				if movie.Position > 0 {
					u.Progress(float32(movie.Percentage) / 100)
				}
			}
			u.Label(cell.Item.Label, ui.GridLabelStyle(u.Height, u.Theme.FontSize, 22, 2))
		})
		if result.Activated != "" {
			a.SwitchPage(path.WithID(path.Movies, result.Activated))
		}
	}
}
