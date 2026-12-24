package localstream

import (
	"net/http"
	"net/url"
	"time"
)

type CollectionInfo struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Movies    []MovieInfo `json:"movies"`
	Shows     []ShowInfo  `json:"shows"`
}

type CollectionListResponse struct {
	Collections []CollectionInfo `json:"collections"`
}

type CollectionDetailResponse struct {
	Collection CollectionInfo `json:"collection"`
	Movies     []MovieInfo    `json:"movies"`
	Shows      []ShowInfo     `json:"shows"`
}

type CollectionRequest struct {
	Name string `json:"name"`
}

func (c *Localstream) Collections() (CollectionListResponse, error) {
	var result CollectionListResponse
	err := c.request(http.MethodGet, "/api/v1/collections", nil, &result)
	for _, collection := range result.Collections {
		c.resolveImages(collection.Movies, collection.Shows)
	}
	return result, err
}

func (c *Localstream) Collection(id string) (CollectionDetailResponse, error) {
	var result CollectionDetailResponse
	err := c.request(http.MethodGet, "/api/v1/collections/"+url.PathEscape(id), nil, &result)
	c.resolveImages(result.Movies, result.Shows)
	c.resolveImages(result.Collection.Movies, result.Collection.Shows)
	return result, err
}

func (c *Localstream) CreateCollection(name string) (CollectionInfo, error) {
	var result CollectionInfo
	err := c.request(http.MethodPost, "/api/v1/collections", CollectionRequest{Name: name}, &result)
	return result, err
}

func (c *Localstream) UpdateCollection(id, name string) (CollectionInfo, error) {
	var result CollectionInfo
	err := c.request(http.MethodPost, "/api/v1/collections/"+url.PathEscape(id)+"/update", CollectionRequest{Name: name}, &result)
	return result, err
}

func (c *Localstream) DeleteCollection(id string) error {
	return c.request(http.MethodDelete, "/api/v1/collections/"+url.PathEscape(id), nil, nil)
}

func (c *Localstream) AddMovieToCollection(collectionID, movieID string) error {
	path := "/api/v1/collections/" + url.PathEscape(collectionID) + "/movies/" + url.PathEscape(movieID)
	return c.request(http.MethodPost, path, nil, nil)
}

func (c *Localstream) RemoveMovieFromCollection(collectionID, movieID string) error {
	path := "/api/v1/collections/" + url.PathEscape(collectionID) + "/movies/" + url.PathEscape(movieID)
	return c.request(http.MethodDelete, path, nil, nil)
}

func (c *Localstream) AddShowToCollection(collectionID, showID string) error {
	path := "/api/v1/collections/" + url.PathEscape(collectionID) + "/shows/" + url.PathEscape(showID)
	return c.request(http.MethodPost, path, nil, nil)
}

func (c *Localstream) RemoveShowFromCollection(collectionID, showID string) error {
	path := "/api/v1/collections/" + url.PathEscape(collectionID) + "/shows/" + url.PathEscape(showID)
	return c.request(http.MethodDelete, path, nil, nil)
}
