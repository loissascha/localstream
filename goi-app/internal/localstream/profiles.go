package localstream

import (
	"encoding/json"
	"fmt"
)

type ProfileResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func (c *Localstream) Profiles() ([]ProfileResponse, bool) {
	c.profileMux.Lock()
	defer c.profileMux.Unlock()
	if c.profilesLoading {
		return nil, true
	}
	if c.cachedProfiles == nil {
		c.profilesLoading = true
		go func() {
			pr, err := c.profiles()
			c.profileMux.Lock()
			defer c.profileMux.Unlock()
			if err == nil {
				c.cachedProfiles = pr
			} else {
				fmt.Println("error loading profiles:", err)
			}
			c.profilesLoading = false
		}()
		return nil, true
	}
	return c.cachedProfiles, false
}

func (c *Localstream) profiles() ([]ProfileResponse, error) {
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
	return result, nil
}
