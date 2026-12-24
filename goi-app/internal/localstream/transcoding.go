package localstream

import (
	"fmt"
	"net/http"
	"net/url"
)

type TranscodeSessionResponse struct {
	ID string `json:"ID"`
}

func (c *Localstream) StartMovieTranscode(movieID string) (TranscodeSessionResponse, error) {
	var result TranscodeSessionResponse
	err := c.request(http.MethodPost, "/api/movies/"+url.PathEscape(movieID)+"/transcode/start", nil, &result)
	return result, err
}

func (c *Localstream) StopMovieTranscode(sessionID string) error {
	return c.request(http.MethodPost, "/api/movies/"+url.PathEscape(sessionID)+"/transcode/stop", nil, nil)
}

func (c *Localstream) GetTranscodedMoviePlaybackUrl(sessionID string) string {
	return fmt.Sprintf("%s/api/movies/%s/transcode/stream?token=%s", c.baseAddress, url.PathEscape(sessionID), url.QueryEscape(c.token))
}

type ReencodeStatus struct {
	ID       string `json:"id"`
	Started  bool   `json:"started"`
	Finished bool   `json:"finished"`
	Failed   bool   `json:"failed"`
	Error    string `json:"error"`
}

type ReencodeResponse struct {
	List []ReencodeStatus `json:"list"`
}

func (c *Localstream) ReencodingMovies() (ReencodeResponse, error) {
	var result ReencodeResponse
	err := c.request(http.MethodGet, "/api/v1/reencoding/movies", nil, &result)
	return result, err
}

func (c *Localstream) StartMovieReencoding(movieID string) (ReencodeStatus, error) {
	var result ReencodeStatus
	err := c.request(http.MethodPost, "/api/v1/reencoding/movie/"+url.PathEscape(movieID), nil, &result)
	return result, err
}
