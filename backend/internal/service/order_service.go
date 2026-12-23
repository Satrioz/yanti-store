package service

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
)

// Order limits. Keep in sync with frontend/src/config/app.config.js.
const (
	MaxQtyPerItem    = 99
	MaxItemsPerOrder = 50
	maxNameLen       = 100
	maxAddressLen    = 500
	maxNoteLen       = 500
	maxVariantLen    = 50
)

var phonePattern = regexp.MustCompile(`^\d{8,15}$`)

// CreateOrderRequest is the input DTO from the HTTP handler.
type CreateOrderRequest struct {
	Items         []OrderItemRequest `json:"items"`
	CustomerName  string             `json:"customer_name"`
	CustomerPhone string             `json:"customer_phone"`
	Address       string             `json:"address"`
	Note          string             `json:"note"`
}

// OrderItemRequest is one line item inside CreateOrderRequest.
type OrderItemRequest struct {
	ProductID int    `json:"product_id"`
	Color     string `json:"color"`
	Size      string `json:"size"`
	Qty       int    `json:"qty"`
}

// OrderService defines the business logic contract for orders.
type OrderService interface {
	Create(req CreateOrderRequest) (*domain.Order, error)
	GetByID(id int) (*domain.Order, error)
}

type orderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
}

// NewOrderService creates an OrderService wired to both repositories.
func NewOrderService(
	orderRepo repository.OrderRepository,
	productRepo repository.ProductRepository,
) OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

func (s *orderService) Create(req CreateOrderRequest) (*domain.Order, error) {
	req = normalize(req)
	if err := validateRequest(req); err != nil {
		return nil, err
	}

	// ── Build order items from server-side prices ─────────────────────
	items := make([]domain.OrderItem, 0, len(req.Items))
	qtyByID := make(map[int]int)
	total := 0

	for _, item := range req.Items {
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, invalid("produk %d tidak ditemukan", item.ProductID)
		}

		subtotal := product.Price * item.Qty
		total += subtotal
		// Same product in different colours/sizes shares one stock pool.
		qtyByID[product.ID] += item.Qty

		items = append(items, domain.OrderItem{
			ProductID: product.ID,
			Name:      product.Name,
			Emoji:     product.Emoji,
			Price:     product.Price,
			Color:     item.Color,
			Size:      item.Size,
			Qty:       item.Qty,
			Subtotal:  subtotal,
		})
	}

	// ── Reserve stock (atomic: all or nothing) ────────────────────────
	if err := s.productRepo.ReserveStock(qtyByID); err != nil {
		return nil, fmt.Errorf("order service - Create: %w", err)
	}

	// ── Persist ───────────────────────────────────────────────────────
	order := &domain.Order{
		Items:         items,
		Total:         total,
		CustomerName:  req.CustomerName,
		CustomerPhone: req.CustomerPhone,
		Address:       req.Address,
		Note:          req.Note,
	}

	saved, err := s.orderRepo.Save(order)
	if err != nil {
		return nil, fmt.Errorf("order service - Create: %w", err)
	}
	return saved, nil
}

func (s *orderService) GetByID(id int) (*domain.Order, error) {
	if id <= 0 {
		return nil, invalid("id pesanan tidak valid")
	}
	order, err := s.orderRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("order service - GetByID: %w", err)
	}
	return order, nil
}

func normalize(req CreateOrderRequest) CreateOrderRequest {
	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.CustomerPhone = strings.TrimSpace(req.CustomerPhone)
	req.Address = strings.TrimSpace(req.Address)
	req.Note = strings.TrimSpace(req.Note)
	for i := range req.Items {
		req.Items[i].Color = strings.TrimSpace(req.Items[i].Color)
		req.Items[i].Size = strings.TrimSpace(req.Items[i].Size)
	}
	return req
}

// validateRequest checks required fields and limits before processing.
func validateRequest(req CreateOrderRequest) error {
	switch {
	case req.CustomerName == "":
		return invalid("nama wajib diisi")
	case utf8.RuneCountInString(req.CustomerName) > maxNameLen:
		return invalid("nama maksimal %d karakter", maxNameLen)
	case req.CustomerPhone == "":
		return invalid("nomor WhatsApp wajib diisi")
	case !phonePattern.MatchString(req.CustomerPhone):
		return invalid("nomor WhatsApp harus 8–15 digit angka")
	case req.Address == "":
		return invalid("alamat wajib diisi")
	case utf8.RuneCountInString(req.Address) > maxAddressLen:
		return invalid("alamat maksimal %d karakter", maxAddressLen)
	case utf8.RuneCountInString(req.Note) > maxNoteLen:
		return invalid("catatan maksimal %d karakter", maxNoteLen)
	case len(req.Items) == 0:
		return invalid("pesanan harus berisi minimal 1 produk")
	case len(req.Items) > MaxItemsPerOrder:
		return invalid("pesanan maksimal %d baris produk", MaxItemsPerOrder)
	}
	for _, item := range req.Items {
		if item.Qty <= 0 || item.Qty > MaxQtyPerItem {
			return invalid("jumlah per produk harus 1–%d", MaxQtyPerItem)
		}
		if utf8.RuneCountInString(item.Color) > maxVariantLen ||
			utf8.RuneCountInString(item.Size) > maxVariantLen {
			return invalid("varian produk terlalu panjang")
		}
	}
	return nil
}

func invalid(format string, args ...any) error {
	return domain.NewError(domain.ErrInvalidInput, format, args...)
}
