package repository

import (
	"sync"

	"github.com/Satrioz/yanti-store/internal/domain"
)

// ProductRepository defines the contract for product data access.
type ProductRepository interface {
	FindAll() ([]domain.Product, error)
	FindByID(id int) (*domain.Product, error)
	// ReserveStock atomically decrements stock for every product in qtyByID.
	// If any product lacks enough stock, nothing is changed and an error
	// wrapping domain.ErrInsufficientStock is returned.
	ReserveStock(qtyByID map[int]int) error
}

type inMemoryProductRepo struct {
	mu       sync.RWMutex
	products []domain.Product
}

// NewProductRepository returns an in-memory ProductRepository with seed data.
func NewProductRepository() ProductRepository {
	return &inMemoryProductRepo{products: seedProducts()}
}

func (r *inMemoryProductRepo) FindAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.Product, len(r.products))
	copy(out, r.products)
	return out, nil
}

func (r *inMemoryProductRepo) FindByID(id int) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if i := r.indexOf(id); i >= 0 {
		p := r.products[i]
		return &p, nil
	}
	return nil, domain.NewError(domain.ErrNotFound, "produk %d tidak ditemukan", id)
}

func (r *inMemoryProductRepo) ReserveStock(qtyByID map[int]int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check everything first so a failed order leaves stock untouched.
	for id, qty := range qtyByID {
		i := r.indexOf(id)
		if i < 0 {
			return domain.NewError(domain.ErrNotFound, "produk %d tidak ditemukan", id)
		}
		if p := r.products[i]; p.Stock < qty {
			return domain.NewError(domain.ErrInsufficientStock,
				"stok %s tidak cukup (sisa %d, diminta %d)", p.Name, p.Stock, qty)
		}
	}
	for id, qty := range qtyByID {
		r.products[r.indexOf(id)].Stock -= qty
	}
	return nil
}

// indexOf must be called with r.mu held.
func (r *inMemoryProductRepo) indexOf(id int) int {
	for i := range r.products {
		if r.products[i].ID == id {
			return i
		}
	}
	return -1
}
