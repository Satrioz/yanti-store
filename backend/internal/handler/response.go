package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/Satrioz/yanti-store/internal/domain"
)

// APIResponse is the standard JSON envelope for all responses.
type APIResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// respondJSON writes a success JSON response.
func respondJSON(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, APIResponse{Success: true, Data: data})
}

// respondError writes a JSON error response.
func respondError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, APIResponse{Success: false, Error: message})
}

// respondServiceError maps a service error to an HTTP status.
// Only domain.Error messages reach the client; anything else is logged
// and answered with a generic 500.
func respondServiceError(w http.ResponseWriter, err error) {
	var de *domain.Error
	if !errors.As(err, &de) {
		log.Printf("internal error: %v", err)
		respondError(w, http.StatusInternalServerError, "terjadi kesalahan di server")
		return
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		respondError(w, http.StatusNotFound, de.Msg)
	case errors.Is(err, domain.ErrInsufficientStock):
		respondError(w, http.StatusConflict, de.Msg)
	default:
		respondError(w, http.StatusBadRequest, de.Msg)
	}
}

// pathID reads the {id} path value as a positive int.
func pathID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil && id > 0
}

func writeJSON(w http.ResponseWriter, status int, body APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write response: %v", err)
	}
}
