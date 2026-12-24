package localstream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func (c *Localstream) request(method, path string, body, result any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseAddress+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("%s %s: %s: %s", method, req.URL.Path, resp.Status, strings.TrimSpace(string(message)))
	}
	if result == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	return json.NewDecoder(resp.Body).Decode(result)
}

func (c *Localstream) imageUrl(path string) string {
	if strings.HasPrefix(path, "/") {
		return c.baseAddress + path
	}
	return path
}

func (c *Localstream) resolveImages(movies []MovieInfo, shows []ShowInfo) {
	for i := range movies {
		movies[i].MediumImageUrl = c.imageUrl(movies[i].MediumImageUrl)
		movies[i].BackdropImageUrl = c.imageUrl(movies[i].BackdropImageUrl)
	}
	for i := range shows {
		shows[i].MediumImageUrl = c.imageUrl(shows[i].MediumImageUrl)
	}
}
