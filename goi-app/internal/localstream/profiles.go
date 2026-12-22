package localstream

import (
	"encoding/json"
	"fmt"
)

type ProfileResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func (c *Client) Profiles() (map[int64]ProfileResponse, error) {
	if c.cachedProfiles == nil {
		pr, err := c.profiles()
		if err != nil {
			return nil, err
		}
		c.cachedProfiles = pr
	}
	return c.cachedProfiles, nil
}

func (c *Client) profiles() (map[int64]ProfileResponse, error) {
	resp, err := c.client.Get(fmt.Sprintf("%s/api/auth/users/list", c.baseAddress))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("request error. Status: %d", resp.StatusCode)
	}

	var result []ProfileResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	m := make(map[int64]ProfileResponse, len(result))
	for _, r := range result {
		m[r.ID] = r
	}
	return m, err
}
