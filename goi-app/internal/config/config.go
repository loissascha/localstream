package config

import (
	"context"
	"encoding/json"
	"time"
	"uuid"

	"github.com/loissascha/goi/storage"
)

const ConfigVersion = "1.0"

type config struct {
	Version       string    `json:"version"`
	Servers       []Server  `json:"servers"`
	ActiveServer  uuid.UUID `json:"ative_server"`
	ActiveProfile string    `json:"active_profile"`
}

type Config struct {
	store storage.Store

	config        config
	serversLookup map[uuid.UUID]Server
}

type Server struct {
	ID      uuid.UUID `json:"id"`
	Address string    `json:"address"`
}

func LoadConfig() (*Config, error) {
	store := storage.Persistent("localstream.io")

	c := Config{
		store:         store,
		serversLookup: map[uuid.UUID]Server{},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := c.loadConfig(ctx)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (c *Config) Servers() []Server {
	return c.config.Servers
}

func (c *Config) AddServer(ctx context.Context, address string) error {
	uid := uuid.NewV7()
	s := Server{
		ID:      uid,
		Address: address,
	}
	c.config.Servers = append(c.config.Servers, s)
	c.saveConfig(ctx)
	c.buildServerLookup(ctx)
	c.SetActiveServer(ctx, uid)
	return nil
}

func (c *Config) SetActiveServer(ctx context.Context, id uuid.UUID) error {
	c.config.ActiveServer = id
	c.config.ActiveProfile = ""
	return c.saveConfig(ctx)
}

func (c *Config) SetActiveProfile(ctx context.Context, id string) error {
	c.config.ActiveProfile = id
	return c.saveConfig(ctx)
}

func (c *Config) ActiveServer() *Server {
	if c.config.ActiveServer == uuid.Nil() {
		return nil
	}
	as, found := c.serversLookup[c.config.ActiveServer]
	if !found {
		return nil
	}
	return &as
}

func (c *Config) ActiveProfile() string {
	return c.config.ActiveProfile
}

func (c *Config) buildServerLookup(ctx context.Context) {
	newLookup := make(map[uuid.UUID]Server, len(c.config.Servers))
	for _, s := range c.config.Servers {
		newLookup[s.ID] = s
	}
	c.serversLookup = newLookup
}

func (c *Config) saveConfig(ctx context.Context) error {
	m, err := json.Marshal(c.config)
	if err != nil {
		return err
	}
	err = c.store.Put(ctx, "config", m)
	if err != nil {
		return err
	}
	return nil
}

func (c *Config) loadConfig(ctx context.Context) error {
	res, err := c.store.Get(ctx, "config")
	if err != nil {
		return nil
	}
	var result config
	err = json.Unmarshal(res, &result)
	if err != nil {
		return err
	}
	c.config = result
	c.buildServerLookup(ctx)
	return nil
}
