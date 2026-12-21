package handler

import (
	"net/http"

	"github.com/loissascha/go-http-server/respond"
	"github.com/loissascha/go-http-server/server"
)

type HealthHandler struct {
	s *server.Server
}

func NewHealthHandler(s *server.Server) *HealthHandler {
	return &HealthHandler{
		s: s,
	}
}

func (h *HealthHandler) RegisterHandlers() {
	h.s.GET("/api/health",
		h.health,
	)
}

func (h *HealthHandler) health(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}
