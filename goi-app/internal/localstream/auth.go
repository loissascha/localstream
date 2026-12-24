package localstream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type LoginResponse struct {
	Token string `json:"token"`
}

type LoginRequest struct {
	Username string `json:"username"`
}

type AdminResponse struct {
	ID      int64 `json:"id"`
	IsAdmin bool  `json:"is_admin"`
}

// Register signs in with the token returned for the new profile.
func (c *Localstream) Register(username string) error {
	var result LoginResponse
	err := c.request(http.MethodPost, "/api/auth/register", LoginRequest{Username: username}, &result)
	if err != nil {
		return err
	}
	c.token = result.Token
	c.loggedIn = true
	c.loggedInUsername = username
	c.profileMux.Lock()
	c.cachedProfiles = nil
	c.profileMux.Unlock()
	return nil
}

func (c *Localstream) IsAdmin() (AdminResponse, error) {
	var result AdminResponse
	err := c.request(http.MethodGet, "/api/auth/user/admin", nil, &result)
	return result, err
}

func (c *Localstream) LoggedIn() bool {
	return c.loggedIn
}

func (c *Localstream) Login(username string) error {
	err := c.loadToken(LoginRequest{
		Username: username,
	})
	if err != nil {
		return err
	}
	c.loggedIn = true
	c.loggedInUsername = username
	fmt.Println("login success, welcome:", username)
	return nil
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
