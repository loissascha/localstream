package localstream

import (
	"net/http"
	"sync"
	"time"
)

type Localstream struct {
	// Set before the first library request. Called from the loading goroutine.
	OnLibraryChanged func()

	client      *http.Client
	baseAddress string

	profileMux      sync.Mutex
	profilesLoading bool
	profilesErr     error
	cachedProfiles  []ProfileResponse

	showsLastSynced   time.Time
	showsMu           sync.RWMutex
	showsRevision     uint64
	cachedShows       []*ShowInfo
	cachedShowsLookup map[string]*ShowInfo

	moviesLastSynced   time.Time
	moviesMu           sync.RWMutex
	moviesRevision     uint64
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
