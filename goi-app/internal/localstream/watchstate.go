package localstream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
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
