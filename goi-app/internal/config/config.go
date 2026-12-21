package config

import (
	"context"
	"encoding/json"

	"github.com/loissascha/goi/storage"
)

type Config struct {
	store storage.Store
}

type Server struct {
	Address string `json:"address"`
}

func LoadConfig() *Config {
	c := Config{}
	c.store = storage.Persistent("localstream.io")
	return &c
}

func (c *Config) SaveServers(ctx context.Context, s []Server) error {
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

func (c *Config) Servers(ctx context.Context) ([]Server, error) {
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
