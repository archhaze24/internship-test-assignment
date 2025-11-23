package handler

import (
	"net/http"
)

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.repo.Ping(); err != nil {
		h.logger.Error("health check failed: database ping error", "error", err)
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("Service Unavailable"))
		return
	}

	h.logger.Debug("health check passed")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
