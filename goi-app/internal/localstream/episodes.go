package localstream

import (
	"fmt"
	"net/http"
	"net/url"
)

type EpisodeInfo struct {
	ID               string         `json:"id"`
	SeasonID         string         `json:"season_id"`
	Number           int            `json:"number"`
	Watchstate       WatchstateInfo `json:"watchstate"`
	Name             string         `json:"name"`
	Summary          string         `json:"summary"`
	MediumImageUrl   string         `json:"medium_image_url"`
	OriginalImageUrl string         `json:"original_image_url"`
	FetchID          int            `json:"fetch_id"`
}

type EpisodeListResponse struct {
	Episodes []EpisodeInfo `json:"episodes"`
}

func (c *Localstream) GetEpisodePlaybackUrl(id string) string {
	return fmt.Sprintf("%s/api/episodes/stream?id=%s&token=%s", c.baseAddress, url.QueryEscape(id), url.QueryEscape(c.token))
}

func (c *Localstream) resolveEpisodeImages(episode *EpisodeInfo) {
	episode.MediumImageUrl = c.imageUrl(episode.MediumImageUrl)
	episode.OriginalImageUrl = c.imageUrl(episode.OriginalImageUrl)
}

func (c *Localstream) Episodes(seasonID string) (EpisodeListResponse, error) {
	var result EpisodeListResponse
	err := c.request(http.MethodGet, "/api/episodes/"+url.PathEscape(seasonID), nil, &result)
	for i := range result.Episodes {
		c.resolveEpisodeImages(&result.Episodes[i])
	}
	return result, err
}

func (c *Localstream) Episode(id string) (EpisodeInfo, error) {
	var result EpisodeInfo
	err := c.request(http.MethodGet, "/api/v1/episodes/"+url.PathEscape(id), nil, &result)
	c.resolveEpisodeImages(&result)
	return result, err
}

func (c *Localstream) NextEpisode(id string) (EpisodeInfo, error) {
	var result EpisodeInfo
	err := c.request(http.MethodGet, "/api/episodes/next/"+url.PathEscape(id), nil, &result)
	c.resolveEpisodeImages(&result)
	return result, err
}
