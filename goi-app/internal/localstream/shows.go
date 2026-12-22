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

func (c *Localstream) Shows() []ShowInfo {
	dur := time.Now().Sub(c.showsLastLoaded)
	if dur > 5*time.Minute {
		c.showsLastLoaded = time.Now()
		go func() {
			resp, err := c.loadShows()
			// TODO: per image load image
			if err != nil {
				fmt.Println("err:", err)
			} else {
				c.cachedShows = resp.Shows
			}
		}()
	}

	return c.cachedShows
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
