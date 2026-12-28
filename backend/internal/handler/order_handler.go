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
// 30 orders per hour, so nobody can hold all stock with fake orders. It is not
// lower because customers of one mobile operator often share an IP.
func NewOrderHandler(svc service.OrderService, trustProxy bool) *OrderHandler {
	return &OrderHandler{
		service:    svc,
		limiter:    NewRateLimiter(30, time.Hour),
		trustProxy: trustProxy,
	}
}

// Create handles POST /api/v1/orders
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	ip := ClientIP(r, h.trustProxy)
	if !h.limiter.Allow(ip) {
		respondError(w, http.StatusTooManyRequests, "terlalu banyak pesanan dari jaringan ini, coba lagi nanti")
		return
	}
	stored := false
	defer func() {
		if !stored {
			h.limiter.Refund(ip) // a rejected order holds no stock
		}
	}()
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
	stored = true
	respondJSON(w, http.StatusCreated, order)
}
