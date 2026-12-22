package localstream

import (
	"net/http"
	"time"
)

type Localstream struct {
	client      *http.Client
	baseAddress string

	cachedProfiles []ProfileResponse

	showsLastLoaded time.Time
	cachedShows     []*ShowInfo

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

		cachedShows: []*ShowInfo{},
	}
}
