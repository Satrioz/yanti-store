package handler

import (
	"net/http"

	"github.com/Satrioz/yanti-store/internal/service"
)

// ProductHandler handles HTTP requests for products.
type ProductHandler struct {
	service service.ProductService
}

// NewProductHandler creates a ProductHandler wired to the given service.
func NewProductHandler(svc service.ProductService) *ProductHandler {
	return &ProductHandler{service: svc}
}

// GetAll handles GET /api/v1/products
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.GetAll()
	if err != nil {
		respondServiceError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, products)
}

// GetByID handles GET /api/v1/products/{id}
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		respondError(w, http.StatusBadRequest, "id produk tidak valid")
		return
	}
	product, err := h.service.GetByID(id)
	if err != nil {
		respondServiceError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, product)
}
