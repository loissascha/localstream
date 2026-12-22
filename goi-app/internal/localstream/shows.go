package localstream

import "time"

type ShowInfo struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Year           int       `json:"year"`
	FetchSource    string    `json:"fetch_source"`
	Description    string    `json:"description"`
	MediumImageUrl string    `json:"medium_image_url"`
	CreatedAt      time.Time `json:"created_at"`
}

type ShowListResponse struct {
	Shows []ShowInfo `json:"shows"`
}

func (c *Localstream) loadShows() {
}
