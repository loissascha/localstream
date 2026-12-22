package localstream

import (
	"fmt"
	"net/http"
	"time"
)

type Localstream struct {
	client         *http.Client
	baseAddress    string
	cachedProfiles []ProfileResponse
}

func NewLocalstream(baseAddress string) *Localstream {
	return &Localstream{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseAddress: baseAddress,
	}
}

func (c *Localstream) Health() error {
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
