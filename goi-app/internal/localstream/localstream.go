package localstream

import (
	"net/http"
	"time"
)

type Localstream struct {
	client      *http.Client
	baseAddress string

	cachedProfiles []ProfileResponse

	showsLastSynced   time.Time
	cachedShows       []*ShowInfo
	cachedShowsLookup map[string]*ShowInfo

	moviesLastSynced   time.Time
	cachedMovies       []*MovieInfo
	cachedMoviesLookup map[string]*MovieInfo

	loggedIn         bool
	loggedInUsername string
	token            string
}

func NewLocalstream(baseAddress string) *Localstream {
	return &Localstream{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseAddress: baseAddress,

		cachedMoviesLookup: map[string]*MovieInfo{},
		cachedMovies:       []*MovieInfo{},
		cachedShowsLookup:  map[string]*ShowInfo{},
		cachedShows:        []*ShowInfo{},
	}
}
