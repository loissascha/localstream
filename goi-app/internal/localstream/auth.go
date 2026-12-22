package localstream

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type LoginResponse struct {
	Token string `json:"token"`
}

type LoginRequest struct {
	Username string `json:"username"`
}

// POST /api/auth/login
func (c *Localstream) loadToken(request LoginRequest) error {
	body, err := json.Marshal(request)
	if err != nil {
		return err
	}
	resp, err := c.client.Post(fmt.Sprintf("%s/api/auth/login", c.baseAddress), "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("request error. Status: %d", resp.StatusCode)
	}

	var result LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return err
	}

	c.token = result.Token
	return nil
}
