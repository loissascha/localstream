package localstream

import (
	"net/http"
	"net/url"
)

const (
	LibraryTypeMovies = "movies"
	LibraryTypeShows  = "shows"
)

type LibraryInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	LibraryType string `json:"library_type"`
}

type LibraryListResponse struct {
	Libraries []LibraryInfo `json:"libraries"`
}

type LibraryResponse struct {
	Library LibraryInfo `json:"library"`
}

type CreateLibraryRequest struct {
	Name        string `json:"name"`
	LibraryType string `json:"type"`
	Path        string `json:"path"`
}

type UpdateLibraryRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	LibraryType string `json:"type"`
	Path        string `json:"path"`
}

func (c *Localstream) Libraries() (LibraryListResponse, error) {
	var result LibraryListResponse
	err := c.request(http.MethodGet, "/api/libraries", nil, &result)
	return result, err
}

func (c *Localstream) CreateLibrary(request CreateLibraryRequest) (LibraryResponse, error) {
	var result LibraryResponse
	err := c.request(http.MethodPost, "/api/admin/libraries/create", request, &result)
	return result, err
}

func (c *Localstream) UpdateLibrary(request UpdateLibraryRequest) (LibraryResponse, error) {
	var result LibraryResponse
	err := c.request(http.MethodPost, "/api/admin/libraries/update", request, &result)
	return result, err
}

func (c *Localstream) DeleteLibrary(id string) error {
	return c.request(http.MethodDelete, "/api/admin/libraries/"+url.PathEscape(id), nil, nil)
}
