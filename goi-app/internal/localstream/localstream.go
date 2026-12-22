package localstream

import (
	"net/http"
	"time"
)

type Localstream struct {
	client      *http.Client
	baseAddress string

	cachedProfiles []ProfileResponse

	showsLastSynced time.Time
	cachedShows     []*ShowInfo

	moviesLastSynced time.Time
	cachedMovies     []*MovieInfo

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

		cachedMovies: []*MovieInfo{},
		cachedShows:  []*ShowInfo{},
	}
}
