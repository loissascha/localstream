package localstream

import (
	"fmt"
	"net/http"
	"net/url"
)

type MovieMetadataInfo struct {
	ID               string `json:"id"`
	MovieID          string `json:"movie_id"`
	Name             string `json:"name"`
	ReleaseYear      int    `json:"release_year"`
	Url              string `json:"url"`
	Description      string `json:"description"`
	MediumImageUrl   string `json:"medium_image_url"`
	BackdropImageUrl string `json:"backdrop_image_url"`
	FetchSource      string `json:"fetch_source"`
}

type MovieSearchResult struct {
	FetchID      int    `json:"id"`
	Adult        bool   `json:"adult"`
	Title        string `json:"original_title"`
	Description  string `json:"overview"`
	ReleaseYear  int    `json:"release_year"`
	BackdropPath string `json:"backdrop_path"`
	PosterPath   string `json:"poster_path"`
}

func (c *Localstream) MovieMetadata(movieID string) ([]MovieMetadataInfo, error) {
	var result []MovieMetadataInfo
	err := c.request(http.MethodGet, "/api/v1/movie/metadata/"+url.PathEscape(movieID), nil, &result)
	for i := range result {
		result[i].MediumImageUrl = c.imageUrl(result[i].MediumImageUrl)
		result[i].BackdropImageUrl = c.imageUrl(result[i].BackdropImageUrl)
	}
	return result, err
}

func (c *Localstream) SearchMovieMetadata(query string) ([]MovieSearchResult, error) {
	var result []MovieSearchResult
	err := c.request(http.MethodPost, "/api/v1/movie/metadata/search?q="+url.QueryEscape(query), nil, &result)
	return result, err
}

func (c *Localstream) SetPrimaryMovieMetadata(movieID, metadataID string) error {
	path := "/api/v1/movie/metadata/" + url.PathEscape(movieID) + "/set/primary/" + url.PathEscape(metadataID)
	return c.request(http.MethodPost, path, nil, nil)
}

func (c *Localstream) SetPrimaryMovieMetadataByFetchID(movieID string, fetchID int) error {
	path := fmt.Sprintf("/api/v1/movie/metadata/%s/set/primary/by-fetchid/%d", url.PathEscape(movieID), fetchID)
	return c.request(http.MethodPost, path, nil, nil)
}

type ShowMetadataInfo struct {
	ID               string `json:"id"`
	ShowID           string `json:"show_id"`
	Name             string `json:"name"`
	Url              string `json:"url"`
	Description      string `json:"description"`
	MediumImageUrl   string `json:"medium_image_url"`
	OriginalImageUrl string `json:"original_image_url"`
	FetchSource      string `json:"fetch_source"`
}

type ShowSearchResult struct {
	Score float64      `json:"score"`
	Show  ShowMetadata `json:"show"`
}

type ShowMetadata struct {
	ID        int        `json:"id"`
	Url       string     `json:"url"`
	Name      string     `json:"name"`
	Genres    []string   `json:"genres"`
	Premiered *string    `json:"premiered"`
	Image     *ShowImage `json:"image"`
	Summary   *string    `json:"summary"`
}

type ShowImage struct {
	Medium   string `json:"medium"`
	Original string `json:"original"`
}

func (c *Localstream) ShowMetadata(showID string) ([]ShowMetadataInfo, error) {
	var result []ShowMetadataInfo
	err := c.request(http.MethodGet, "/api/v1/show/metadata/"+url.PathEscape(showID), nil, &result)
	for i := range result {
		result[i].MediumImageUrl = c.imageUrl(result[i].MediumImageUrl)
		result[i].OriginalImageUrl = c.imageUrl(result[i].OriginalImageUrl)
	}
	return result, err
}

func (c *Localstream) SearchShowMetadata(query string) ([]ShowSearchResult, error) {
	var result []ShowSearchResult
	err := c.request(http.MethodPost, "/api/v1/show/metadata/search?q="+url.QueryEscape(query), nil, &result)
	return result, err
}

func (c *Localstream) SetPrimaryShowMetadata(showID, metadataID string) error {
	path := "/api/v1/show/metadata/" + url.PathEscape(showID) + "/set/primary/" + url.PathEscape(metadataID)
	return c.request(http.MethodPost, path, nil, nil)
}

func (c *Localstream) SetPrimaryShowMetadataByFetchID(showID string, fetchID int) error {
	path := fmt.Sprintf("/api/v1/show/metadata/%s/set/primary/by-fetchid/%d", url.PathEscape(showID), fetchID)
	return c.request(http.MethodPost, path, nil, nil)
}

type SeasonMetadataInfo struct {
	ID               string `json:"id"`
	SeasonID         string `json:"season_id"`
	Url              string `json:"url"`
	Number           int    `json:"number"`
	Summary          string `json:"summary"`
	PremiereDate     string `json:"premiere_date"`
	MediumImageUrl   string `json:"medium_image_url"`
	OriginalImageUrl string `json:"original_image_url"`
	FetchID          int    `json:"fetch_id"`
	FetchSource      string `json:"fetch_source"`
}

func (c *Localstream) SeasonMetadata(seasonID string) (SeasonMetadataInfo, error) {
	var result SeasonMetadataInfo
	err := c.request(http.MethodGet, "/api/v1/season/metadata/by-season/"+url.PathEscape(seasonID), nil, &result)
	result.MediumImageUrl = c.imageUrl(result.MediumImageUrl)
	result.OriginalImageUrl = c.imageUrl(result.OriginalImageUrl)
	return result, err
}

func (c *Localstream) SeasonMetadataByShow(showID string) ([]SeasonMetadataInfo, error) {
	var result []SeasonMetadataInfo
	err := c.request(http.MethodGet, "/api/v1/season/metadata/"+url.PathEscape(showID), nil, &result)
	for i := range result {
		result[i].MediumImageUrl = c.imageUrl(result[i].MediumImageUrl)
		result[i].OriginalImageUrl = c.imageUrl(result[i].OriginalImageUrl)
	}
	return result, err
}

type EpisodeMetadataInfo struct {
	ID               string `json:"id"`
	EpisodeID        string `json:"episode_id"`
	Url              string `json:"url"`
	Name             string `json:"name"`
	Number           int    `json:"number"`
	Summary          string `json:"summary"`
	MediumImageUrl   string `json:"medium_image_url"`
	OriginalImageUrl string `json:"original_image_url"`
	FetchID          int    `json:"fetch_id"`
	FetchSource      string `json:"fetch_source"`
}

func (c *Localstream) EpisodeMetadata(episodeID string) (EpisodeMetadataInfo, error) {
	return c.loadEpisodeMetadata("/api/v1/episode/metadata/by-episode/" + url.PathEscape(episodeID))
}

func (c *Localstream) EpisodeMetadataByNumber(showID string, seasonNumber, episodeNumber int) (EpisodeMetadataInfo, error) {
	path := fmt.Sprintf("/api/v1/episode/metadata/%s/%d/%d", url.PathEscape(showID), seasonNumber, episodeNumber)
	return c.loadEpisodeMetadata(path)
}

func (c *Localstream) loadEpisodeMetadata(path string) (EpisodeMetadataInfo, error) {
	var result EpisodeMetadataInfo
	err := c.request(http.MethodGet, path, nil, &result)
	result.MediumImageUrl = c.imageUrl(result.MediumImageUrl)
	result.OriginalImageUrl = c.imageUrl(result.OriginalImageUrl)
	return result, err
}

func (c *Localstream) EpisodeMetadataByShow(showID string) ([]EpisodeMetadataInfo, error) {
	var result []EpisodeMetadataInfo
	err := c.request(http.MethodGet, "/api/v1/episode/metadata/"+url.PathEscape(showID), nil, &result)
	for i := range result {
		result[i].MediumImageUrl = c.imageUrl(result[i].MediumImageUrl)
		result[i].OriginalImageUrl = c.imageUrl(result[i].OriginalImageUrl)
	}
	return result, err
}
