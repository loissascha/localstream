package localstream

import (
	"net/http"
	"net/url"
)

type SearchResponse struct {
	Shows  []ShowInfo  `json:"shows"`
	Movies []MovieInfo `json:"movies"`
}

func (c *Localstream) Search(query string) (SearchResponse, error) {
	var result SearchResponse
	err := c.request(http.MethodGet, "/api/v1/search?q="+url.QueryEscape(query), nil, &result)
	c.resolveImages(result.Movies, result.Shows)
	return result, err
}
