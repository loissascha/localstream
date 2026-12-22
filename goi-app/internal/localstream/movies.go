package localstream

import (
	"encoding/json"
	"fmt"
	"image"
	"net/http"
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

func (c *Localstream) Movies() []*MovieInfo {
	dur := time.Now().Sub(c.moviesLastSynced)
	if dur > 5*time.Minute {
		c.moviesLastSynced = time.Now()
		go func() {
			resp, err := c.loadMovies()
			if err != nil {
				fmt.Println("err:", err)
			} else {
				newMovies := []*MovieInfo{}
				for _, m := range resp.Movies {
					mi := MovieInfo{
						ID:               m.ID,
						Name:             m.Name,
						Year:             m.Year,
						Description:      m.Description,
						MediumImageUrl:   m.MediumImageUrl,
						BackdropImageUrl: m.BackdropImageUrl,
						FetchSource:      m.FetchSource,
						CreatedAt:        m.CreatedAt,
						Position:         m.Position,
						Duration:         m.Duration,
						Finished:         m.Finished,
						Percentage:       m.Percentage,
						Playable:         m.Playable,
						HadErrors:        m.HadErrors,
						HadWarnings:      m.HadWarnings,
					}
					// if m.MediumImageUrl != "" {
					// 	go func(movieInfo *MovieInfo) {
					// 		i, err := loadImage(fmt.Sprintf("%s%s", c.baseAddress, m.MediumImageUrl))
					// 		if err != nil {
					// 			fmt.Println("error loading image:", err)
					// 		} else {
					// 			movieInfo.Image = i
					// 		}
					// 	}(&mi)
					// }
					newMovies = append(newMovies, &mi)
				}
				c.cachedMovies = newMovies
			}
		}()
	}

	return c.cachedMovies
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
