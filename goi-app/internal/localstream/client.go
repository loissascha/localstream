package localstream

import (
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	client         *http.Client
	baseAddress    string
	cachedProfiles map[int64]ProfileResponse
}

func NewClient(baseAddress string) *Client {
	return &Client{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseAddress: baseAddress,
	}
}

func (c *Client) Health() error {
	resp, err := c.client.Get(fmt.Sprintf("%s/api/health", c.baseAddress))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("request error. Status: %d", resp.StatusCode)
	}
	return nil
}
