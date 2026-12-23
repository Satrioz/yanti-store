package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Satrioz/yanti-store/internal/service"
)

// maxOrderBodyBytes caps the size of a POST /orders body.
const maxOrderBodyBytes = 64 << 10 // 64 KiB

// OrderHandler handles the public order API.
type OrderHandler struct {
	service    service.OrderService
	limiter    *RateLimiter
	trustProxy bool
}

// NewOrderHandler creates an OrderHandler. Each IP may place at most
// 10 orders per hour, so nobody can hold all stock with fake orders.
func NewOrderHandler(svc service.OrderService, trustProxy bool) *OrderHandler {
	return &OrderHandler{
		service:    svc,
		limiter:    NewRateLimiter(10, time.Hour),
		trustProxy: trustProxy,
	}
}

// Create handles POST /api/v1/orders
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.Allow(ClientIP(r, h.trustProxy)) {
		respondError(w, http.StatusTooManyRequests, "terlalu banyak pesanan dari perangkat ini, coba lagi nanti")
		return
	}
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
