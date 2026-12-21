package config

import (
	"context"
	"encoding/json"
	"time"

	"github.com/loissascha/goi/storage"
)

type Config struct {
	store   storage.Store
	servers []Server
}

type Server struct {
	Address string `json:"address"`
}

func LoadConfig() (*Config, error) {
	store := storage.Persistent("localstream.io")

	c := Config{
		store:   store,
		servers: []Server{},
	}

	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)

	servers, err := c.loadServers(ctx)
	if err != nil {
		return nil, err
	}

	c.servers = servers

	return &c, nil
}

func (c *Config) Servers() []Server {
	return c.servers
}

func (c *Config) SetServers(s []Server) error {
	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
	return c.saveServers(ctx, s)
}

func (c *Config) saveServers(ctx context.Context, s []Server) error {
	m, err := json.Marshal(s)
	if err != nil {
		return err
	}
	err = c.store.Put(ctx, "servers", m)
	if err != nil {
		return err
	}
	return nil
}

func (c *Config) loadServers(ctx context.Context) ([]Server, error) {
	result := []Server{}
	res, err := c.store.Get(ctx, "servers")
	if err != nil {
		return result, nil
	}
	err = json.Unmarshal(res, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
