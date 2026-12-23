package handler

import (
	"net/http"

	"github.com/Satrioz/yanti-store/internal/service"
)

// StoreHandler serves the public store profile.
type StoreHandler struct{ service service.StoreService }

// NewStoreHandler creates a StoreHandler.
func NewStoreHandler(svc service.StoreService) *StoreHandler { return &StoreHandler{service: svc} }

// Info handles GET /api/v1/store: name, WhatsApp, address, hours, zones.
func (h *StoreHandler) Info(w http.ResponseWriter, r *http.Request) {
	info, err := h.service.Info()
	if err != nil {
		respondServiceError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	respondJSON(w, http.StatusOK, info)
}
