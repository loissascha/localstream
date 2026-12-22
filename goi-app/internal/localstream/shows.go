package localstream

import (
	"encoding/json"
	"fmt"
	"image"
	"net/http"
	"time"
)

type ShowInfo struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	Year           int         `json:"year"`
	FetchSource    string      `json:"fetch_source"`
	Description    string      `json:"description"`
	MediumImageUrl string      `json:"medium_image_url"`
	CreatedAt      time.Time   `json:"created_at"`
	Image          image.Image `json:"-"`
}

type ShowListResponse struct {
	Shows []ShowInfo `json:"shows"`
}

func (c *Localstream) Show(id string) *ShowInfo {
	s, found := c.cachedShowsLookup[id]
	if !found {
		return nil
	}
	return s
}

func (c *Localstream) Shows() []*ShowInfo {
	dur := time.Now().Sub(c.showsLastSynced)
	if dur > 5*time.Minute {
		c.showsLastSynced = time.Now()
		go func() {
			resp, err := c.loadShows()
			if err != nil {
				fmt.Println("err:", err)
			} else {
				newShows := []*ShowInfo{}
				for _, s := range resp.Shows {
					si := ShowInfo{
						ID:          s.ID,
						Name:        s.Name,
						Year:        s.Year,
						FetchSource: s.FetchSource,
						Description: s.Description,
						CreatedAt:   s.CreatedAt,
					}
					if s.MediumImageUrl != "" {
						si.MediumImageUrl = c.baseAddress + s.MediumImageUrl
					}
					// if s.MediumImageUrl != "" {
					// 	go func(showInfo *ShowInfo) {
					// 		i, err := loadImage(fmt.Sprintf("%s%s", c.baseAddress, s.MediumImageUrl))
					// 		if err != nil {
					// 			fmt.Println("error loading image:", err)
					// 		} else {
					// 			showInfo.Image = i
					// 		}
					// 	}(&si)
					// }
					newShows = append(newShows, &si)
				}
				c.cachedShows = newShows
				c.reloadShowsLookup()
			}
		}()
	}

	return c.cachedShows
}

func (c *Localstream) reloadShowsLookup() {
	newLookup := make(map[string]*ShowInfo, len(c.cachedShows))
	for _, s := range c.cachedShows {
		newLookup[s.ID] = s
	}
	c.cachedShowsLookup = newLookup
}

// GET /api/shows
func (c *Localstream) loadShows() (ShowListResponse, error) {
	var result ShowListResponse

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/shows", c.baseAddress), nil)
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
