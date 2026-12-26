package localstream

import (
	"encoding/json"
	"fmt"
	"image"
	"net/http"
	"net/url"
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

func (c *Localstream) ShowDetails(id string) (ShowInfo, error) {
	var result ShowInfo
	err := c.request(http.MethodGet, "/api/show/"+url.PathEscape(id), nil, &result)
	result.MediumImageUrl = c.imageUrl(result.MediumImageUrl)
	return result, err
}

func (c *Localstream) Show(id string) *ShowInfo {
	c.showsMu.RLock()
	defer c.showsMu.RUnlock()
	s, found := c.cachedShowsLookup[id]
	if !found {
		return nil
	}
	return s
}

func (c *Localstream) Shows() ([]*ShowInfo, uint64) {
	c.showsMu.Lock()
	defer c.showsMu.Unlock()
	dur := time.Now().Sub(c.showsLastSynced)
	if dur > 15*time.Minute {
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
					newShows = append(newShows, &si)
				}
				newLookup := c.buildShowsLookup(newShows)

				c.showsMu.Lock()
				c.cachedShows = newShows
				c.cachedShowsLookup = newLookup
				c.showsRevision++
				c.showsMu.Unlock()
				if c.OnLibraryChanged != nil {
					c.OnLibraryChanged()
				}
			}
		}()
	}
	return c.cachedShows, c.showsRevision
}

func (c *Localstream) buildShowsLookup(input []*ShowInfo) map[string]*ShowInfo {
	newLookup := make(map[string]*ShowInfo, len(input))
	for _, s := range input {
		newLookup[s.ID] = s
	}
	return newLookup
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
