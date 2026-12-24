package localstream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type WatchstateInfo struct {
	Position   float64 `json:"position"`
	Duration   float64 `json:"duration"`
	Percentage float64 `json:"percentage"`
	Finished   bool    `json:"finished"`
}

type SaveEpisodeWatchstateRequest struct {
	ShowID    string  `json:"show_id"`
	SeasonID  string  `json:"season_id"`
	EpisodeID string  `json:"episode_id"`
	Position  float64 `json:"position"`
	Duration  float64 `json:"duration"`
	Finished  bool    `json:"finished"`
}

type EpisodeWatchstateResponse struct {
	WatchstateInfo
	ID          string      `json:"id"`
	ShowID      string      `json:"show_id"`
	ShowInfo    ShowInfo    `json:"show_info"`
	SeasonID    string      `json:"season_id"`
	SeasonInfo  SeasonInfo  `json:"season_info"`
	EpisodeID   string      `json:"episode_id"`
	EpisodeInfo EpisodeInfo `json:"episode_info"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type MovieWatchstateResponse struct {
	WatchstateInfo
	ID        string    `json:"id"`
	MovieID   string    `json:"movie_id"`
	MovieInfo MovieInfo `json:"movie_info"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LatestMovieWatchstatesResponse struct {
	Watchstates []MovieWatchstateResponse `json:"watchstates"`
}

type LatestShowWatchstatesResponse struct {
	Watchstates []EpisodeWatchstateResponse `json:"watchstates"`
}

func (c *Localstream) MovieWatchstate(movieID string) (WatchstateInfo, error) {
	var result WatchstateInfo
	err := c.request(http.MethodGet, "/api/v1/watchstate/movie/"+url.PathEscape(movieID), nil, &result)
	return result, err
}

func (c *Localstream) LatestMovieWatchstates() (LatestMovieWatchstatesResponse, error) {
	var result LatestMovieWatchstatesResponse
	err := c.request(http.MethodGet, "/api/v1/watchstate/movie/latest", nil, &result)
	for i := range result.Watchstates {
		movie := &result.Watchstates[i].MovieInfo
		movie.MediumImageUrl = c.imageUrl(movie.MediumImageUrl)
		movie.BackdropImageUrl = c.imageUrl(movie.BackdropImageUrl)
	}
	return result, err
}

func (c *Localstream) SetMovieWatchstateFinished(movieID string) (WatchstateInfo, error) {
	var result WatchstateInfo
	err := c.request(http.MethodPost, "/api/v1/watchstate/movie/"+url.PathEscape(movieID)+"/finished", nil, &result)
	return result, err
}

func (c *Localstream) DeleteMovieWatchstate(movieID string) error {
	return c.request(http.MethodDelete, "/api/v1/watchstate/movie/"+url.PathEscape(movieID)+"/delete", nil, nil)
}

func (c *Localstream) SaveEpisodeWatchstate(request SaveEpisodeWatchstateRequest) (EpisodeWatchstateResponse, error) {
	var result EpisodeWatchstateResponse
	err := c.request(http.MethodPost, "/api/watchstate", request, &result)
	return result, err
}

func (c *Localstream) EpisodeWatchstate(episodeID string) (EpisodeWatchstateResponse, error) {
	var result EpisodeWatchstateResponse
	err := c.request(http.MethodGet, "/api/watchstate/episode/"+url.PathEscape(episodeID), nil, &result)
	return result, err
}

func (c *Localstream) ShowWatchstate(showID string) (EpisodeWatchstateResponse, error) {
	var result EpisodeWatchstateResponse
	err := c.request(http.MethodGet, "/api/watchstate/show/"+url.PathEscape(showID), nil, &result)
	c.resolveEpisodeImages(&result.EpisodeInfo)
	return result, err
}

func (c *Localstream) LatestShowWatchstates() (LatestShowWatchstatesResponse, error) {
	var result LatestShowWatchstatesResponse
	err := c.request(http.MethodGet, "/api/watchstate/latest/shows", nil, &result)
	for i := range result.Watchstates {
		state := &result.Watchstates[i]
		state.ShowInfo.MediumImageUrl = c.imageUrl(state.ShowInfo.MediumImageUrl)
		c.resolveEpisodeImages(&state.EpisodeInfo)
	}
	return result, err
}

func (c *Localstream) SetEpisodeWatchstateFinished(episodeID string) (EpisodeWatchstateResponse, error) {
	var result EpisodeWatchstateResponse
	err := c.request(http.MethodPost, "/api/watchstate/episode/"+url.PathEscape(episodeID)+"/finished", nil, &result)
	return result, err
}

func (c *Localstream) DeleteEpisodeWatchstate(episodeID string) error {
	return c.request(http.MethodDelete, "/api/watchstate/episode/"+url.PathEscape(episodeID)+"/delete", nil, nil)
}

type SaveMovieWatchstateRequest struct {
	MovieID  string  `json:"movie_id"`
	Position float64 `json:"position"`
	Duration float64 `json:"duration"`
	Finished bool    `json:"finished"`
}

func (c *Localstream) SaveMovieWatchstate(request SaveMovieWatchstateRequest) (WatchstateInfo, error) {
	var result WatchstateInfo
	body, err := json.Marshal(request)
	if err != nil {
		return result, err
	}

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/v1/movie/watchstate", c.baseAddress), bytes.NewReader(body))
	if err != nil {
		return result, err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))

	resp, err := c.client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return result, fmt.Errorf("request error. Status: %d", resp.StatusCode)
	}

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return result, err
	}

	return result, nil
}
