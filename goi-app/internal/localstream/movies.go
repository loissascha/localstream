package localstream

import (
	"encoding/json"
	"fmt"
	"image"
	"net/http"
	"net/url"
	"time"
)

type MovieListResponse struct {
	Movies []MovieInfo `json:"movies"`
}

type MovieInfo struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Year             int         `json:"year"`
	Description      string      `json:"description"`
	FetchSource      string      `json:"fetch_source"`
	MediumImageUrl   string      `json:"medium_image_url"`
	BackdropImageUrl string      `json:"backdrop_image_url"`
	Position         float64     `json:"position"`
	Duration         float64     `json:"duration"`
	Finished         bool        `json:"finished"`
	Percentage       float64     `json:"percentage"`
	CreatedAt        time.Time   `json:"created_at"`
	Playable         bool        `json:"playable"`
	HadErrors        bool        `json:"had_errors"`
	HadWarnings      bool        `json:"had_warnings"`
	Image            image.Image `json:"-"`
	BackdropImage    image.Image `json:"-"`
}

func (c *Localstream) GetMoviePlaybackUrl(id string) string {
	return fmt.Sprintf("%s/api/movies/stream?id=%s&token=%s", c.baseAddress, url.QueryEscape(id), url.QueryEscape(c.token))
}

func (c *Localstream) MovieDetails(id string) (MovieInfo, error) {
	var result MovieInfo
	err := c.request(http.MethodGet, "/api/v1/movies/"+url.PathEscape(id), nil, &result)
	result.MediumImageUrl = c.imageUrl(result.MediumImageUrl)
	result.BackdropImageUrl = c.imageUrl(result.BackdropImageUrl)
	return result, err
}

func (c *Localstream) Movie(id string) *MovieInfo {
	c.moviesMu.RLock()
	defer c.moviesMu.RUnlock()
	m, found := c.cachedMoviesLookup[id]
	if !found {
		return nil
	}
	return m
}

func (c *Localstream) Movies() ([]*MovieInfo, uint64) {
	c.moviesMu.Lock()
	defer c.moviesMu.Unlock()
	dur := time.Now().Sub(c.moviesLastSynced)
	if dur > 15*time.Minute {
		c.moviesLastSynced = time.Now()
		go func() {
			resp, err := c.loadMovies()
			if err != nil {
				fmt.Println("err:", err)
			} else {
				newMovies := []*MovieInfo{}
				for _, m := range resp.Movies {
					mi := MovieInfo{
						ID:          m.ID,
						Name:        m.Name,
						Year:        m.Year,
						Description: m.Description,
						FetchSource: m.FetchSource,
						CreatedAt:   m.CreatedAt,
						Position:    m.Position,
						Duration:    m.Duration,
						Finished:    m.Finished,
						Percentage:  m.Percentage,
						Playable:    m.Playable,
						HadErrors:   m.HadErrors,
						HadWarnings: m.HadWarnings,
					}
					if m.MediumImageUrl != "" {
						mi.MediumImageUrl = c.baseAddress + m.MediumImageUrl
					}
					if m.BackdropImageUrl != "" {
						mi.BackdropImageUrl = c.baseAddress + m.BackdropImageUrl
					}
					newMovies = append(newMovies, &mi)
				}
				newLookup := c.buildMoviesLookup(newMovies)

				c.moviesMu.Lock()
				c.cachedMovies = newMovies
				c.cachedMoviesLookup = newLookup
				c.moviesRevision++
				c.moviesMu.Unlock()
				if c.OnLibraryChanged != nil {
					c.OnLibraryChanged()
				}
			}
		}()
	}

	return c.cachedMovies, c.moviesRevision
}

func (c *Localstream) buildMoviesLookup(input []*MovieInfo) map[string]*MovieInfo {
	newLookup := make(map[string]*MovieInfo, len(input))
	for _, m := range input {
		newLookup[m.ID] = m
	}
	return newLookup
}

// GET /api/v1/movies/list
func (c *Localstream) loadMovies() (MovieListResponse, error) {
	var result MovieListResponse

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/movies/list", c.baseAddress), nil)
	if err != nil {
		return result, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))

	resp, err := c.client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return result, err
	}
	return result, nil
}
