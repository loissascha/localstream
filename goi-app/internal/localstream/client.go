package localstream

import (
	"net/http"
	"time"
)

type Client struct {
	http *http.Client
}

func NewClient(baseAddress string) *Client {

	return &Client{
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}
