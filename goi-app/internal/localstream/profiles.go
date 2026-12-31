package localstream

import (
	"encoding/json"
	"fmt"
)

type ProfileResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func (c *Localstream) RetryProfiles() {
	c.profileMux.Lock()
	c.profilesErr = nil
	c.profileMux.Unlock()
}

func (c *Localstream) Profiles() ([]ProfileResponse, bool, error) {
	c.profileMux.Lock()
	defer c.profileMux.Unlock()
	if c.profilesErr != nil {
		return nil, false, c.profilesErr
	}
	if c.profilesLoading {
		return nil, true, nil
	}
	if c.cachedProfiles == nil {
		c.profilesLoading = true
		go func() {
			pr, err := c.profiles()
			c.profileMux.Lock()
			if err == nil && pr == nil {
				pr = []ProfileResponse{}
			}
			c.cachedProfiles, c.profilesErr = pr, err
			c.profilesLoading = false
			c.profileMux.Unlock()
			if c.OnLibraryChanged != nil {
				c.OnLibraryChanged()
			}
		}()
		return nil, true, nil
	}
	return c.cachedProfiles, false, nil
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
