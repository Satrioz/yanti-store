package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Satrioz/yanti-store/internal/service"
)

// maxOrderBodyBytes caps the size of a POST /orders body.
const maxOrderBodyBytes = 64 << 10 // 64 KiB

// OrderHandler handles HTTP requests for orders.
type OrderHandler struct {
	service service.OrderService
}

// NewOrderHandler creates an OrderHandler wired to the given service.
func NewOrderHandler(svc service.OrderService) *OrderHandler {
	return &OrderHandler{service: svc}
}

// Create handles POST /api/v1/orders
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxOrderBodyBytes)

	var req service.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			respondError(w, http.StatusRequestEntityTooLarge, "data pesanan terlalu besar")
			return
		}
		respondError(w, http.StatusBadRequest, "format data pesanan tidak valid")
		return
	}

	order, err := h.service.Create(req)
	if err != nil {
		respondServiceError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, order)
}

// GetByID handles GET /api/v1/orders/{id}. Admin only: it returns the
// customer's name, phone and address, so main.go wraps it in RequireToken.
func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		respondError(w, http.StatusBadRequest, "id pesanan tidak valid")
		return
	}
	order, err := h.service.GetByID(id)
	if err != nil {
		respondServiceError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, order)
}
