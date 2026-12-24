package localstream

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type WatchstateInfo struct {
	Position   float64 `json:"position"`
	Duration   float64 `json:"duration"`
	Percentage float64 `json:"percentage"`
	Finished   bool    `json:"finished"`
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
	resp, err := c.client.Post(fmt.Sprintf("%s/api/v1/movie/watchstate", c.baseAddress), "application/json", bytes.NewReader(body))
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
