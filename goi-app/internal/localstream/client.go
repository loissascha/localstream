package localstream

import (
	"net/http"
	"time"
)

type Client struct {
	http        *http.Client
	baseAddress string
}

func NewClient(baseAddress string) *Client {
	return &Client{
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseAddress: baseAddress,
	}
}

func (c *Client) Health() {

}
