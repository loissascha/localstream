package config

import (
	"context"
	"encoding/json"
	"slices"
	"time"
	"uuid"

	"github.com/loissascha/goi/storage"
)

type Config struct {
	store        storage.Store
	activeServer uuid.UUID
	servers      map[uuid.UUID]Server
}

type Server struct {
	ID      uuid.UUID `json:"id"`
	Address string    `json:"address"`
}

func LoadConfig() (*Config, error) {
	store := storage.Persistent("localstream.io")

	c := Config{
		store:   store,
		servers: map[uuid.UUID]Server{},
	}

	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)

	err := c.loadServers(ctx)
	if err != nil {
		return nil, err
	}
	err = c.loadActiveServer(ctx)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (c *Config) Servers() []Server {
	s := make([]Server, 0, len(c.servers))
	for _, cs := range c.servers {
		s = append(s, cs)
	}
	slices.SortFunc(s, func(a Server, b Server) int {
		if a.ID.String() < b.ID.String() {
			return -1
		}
		if a.ID.String() > b.ID.String() {
			return 1
		}
		return 0
	})
	return s
}

func (c *Config) SaveServers() error {
	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
	return c.saveServers(ctx, c.servers)
}

func (c *Config) AddServer(ctx context.Context, address string) error {
	uid := uuid.NewV7()
	c.servers[uid] = Server{
		ID:      uid,
		Address: address,
	}
	err := c.saveServers(ctx, c.servers)
	if err != nil {
		return err
	}
	c.SetActiveServer(ctx, uid)
	return nil
}

func (c *Config) SetActiveServer(ctx context.Context, id uuid.UUID) error {
	c.activeServer = id
	c.saveActiveServer(ctx)
	return nil
}

func (c *Config) ActiveServer() *Server {
	if c.activeServer == uuid.Nil() {
		return nil
	}
	as, found := c.servers[c.activeServer]
	if !found {
		return nil
	}
	return &as
}

func (c *Config) saveServers(ctx context.Context, s map[uuid.UUID]Server) error {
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

func (c *Config) saveActiveServer(ctx context.Context) error {
	m, err := json.Marshal(c.activeServer)
	if err != nil {
		return err
	}
	err = c.store.Put(ctx, "active_server", m)
	if err != nil {
		return err
	}
	return nil
}

func (c *Config) loadActiveServer(ctx context.Context) error {
	activeServer := uuid.Nil()
	res, err := c.store.Get(ctx, "active_server")
	if err != nil {
		c.activeServer = activeServer
		return nil
	}
	err = json.Unmarshal(res, &activeServer)
	if err != nil {
		return err
	}
	c.activeServer = activeServer
	return nil
}

func (c *Config) loadServers(ctx context.Context) error {
	result := map[uuid.UUID]Server{}
	res, err := c.store.Get(ctx, "servers")
	if err != nil {
		return nil
	}
	err = json.Unmarshal(res, &result)
	if err != nil {
		return err
	}
	c.servers = result
	return nil
}
