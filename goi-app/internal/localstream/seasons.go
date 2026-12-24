package localstream

import (
	"net/http"
	"net/url"
)

type SeasonInfo struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
}

type SeasonListResponse struct {
	Seasons []SeasonInfo `json:"seasons"`
}

func (c *Localstream) Seasons(showID string) (SeasonListResponse, error) {
	var result SeasonListResponse
	err := c.request(http.MethodGet, "/api/v1/seasons/show/"+url.PathEscape(showID), nil, &result)
	return result, err
}

func (c *Localstream) Season(id string) (SeasonInfo, error) {
	var result SeasonInfo
	err := c.request(http.MethodGet, "/api/v1/seasons/"+url.PathEscape(id), nil, &result)
	return result, err
}
