package service

import (
	"fmt"
	"regexp"
	"strings"
	"time"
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

	// PendingOrderTTL is how long an unconfirmed order holds stock.
	PendingOrderTTL = 24 * time.Hour
)

var phonePattern = regexp.MustCompile(`^\d{8,15}$`)

// CreateOrderRequest is the input DTO from the HTTP handler.
type CreateOrderRequest struct {
	Items          []OrderItemRequest `json:"items"`
	CustomerName   string             `json:"customer_name"`
	CustomerPhone  string             `json:"customer_phone"`
	Address        string             `json:"address"`
	Note           string             `json:"note"`
	DeliveryMethod string             `json:"delivery_method"` // ambil | antar | luar
	ZoneID         int                `json:"zone_id"`         // required for "antar"
	PaymentMethod  string             `json:"payment_method"`  // cod | transfer
}

// OrderItemRequest is one line item inside CreateOrderRequest.
type OrderItemRequest struct {
	ProductID int `json:"product_id"`
	VariantID int `json:"variant_id"`
	Qty       int `json:"qty"`
}

// OrderService defines the business logic contract for orders.
type OrderService interface {
	Create(req CreateOrderRequest) (*domain.Order, error)
	GetByID(id int) (*domain.Order, error)
	List(status string) ([]domain.Order, error)
	UpdateStatus(id int, to string) error
	CancelExpired(now time.Time) (int, error)
	Stats(now time.Time) (*domain.Stats, error)
}

type orderService struct {
	orders   repository.OrderRepository
	products repository.ProductRepository
	store    repository.StoreRepository
}

// NewOrderService creates an OrderService wired to its repositories.
func NewOrderService(
	orders repository.OrderRepository,
	products repository.ProductRepository,
	store repository.StoreRepository,
) OrderService {
	return &orderService{orders: orders, products: products, store: store}
}

func (s *orderService) Create(req CreateOrderRequest) (*domain.Order, error) {
	req = normalize(req)
	if err := validateRequest(req); err != nil {
		return nil, err
	}

	order := &domain.Order{
		CustomerName:   req.CustomerName,
		CustomerPhone:  req.CustomerPhone,
		Address:        req.Address,
		Note:           req.Note,
		DeliveryMethod: req.DeliveryMethod,
		PaymentMethod:  req.PaymentMethod,
	}

	// ── Shipping ──────────────────────────────────────────────────────
	if req.DeliveryMethod == domain.DeliveryLocal {
		zone, err := s.store.FindZone(req.ZoneID)
		if err != nil {
			return nil, err
		}
		order.ZoneName, order.ShippingFee = zone.Name, zone.Fee
	}

	// ── Items from server-side prices; merge repeated variants ────────
	index := map[int]int{} // variant ID → position in order.Items
	for _, item := range req.Items {
		product, err := s.products.FindByID(item.ProductID)
		if err != nil || !product.Active {
			return nil, invalid("produk %d tidak tersedia", item.ProductID)
		}
		variant, ok := findVariant(product, item.VariantID)
		if !ok {
			return nil, invalid("pilihan varian %s tidak tersedia", product.Name)
		}
		if i, seen := index[variant.ID]; seen {
			order.Items[i].Qty += item.Qty
			if order.Items[i].Qty > MaxQtyPerItem {
				return nil, invalid("jumlah per produk maksimal %d", MaxQtyPerItem)
			}
			order.Items[i].Subtotal = order.Items[i].Price * order.Items[i].Qty
			continue
		}
		index[variant.ID] = len(order.Items)
		order.Items = append(order.Items, domain.OrderItem{
			ProductID: product.ID,
			VariantID: variant.ID,
			Name:      product.Name,
			Emoji:     product.Emoji,
			Price:     product.Price,
			Color:     variant.Color,
			Size:      variant.Size,
			Qty:       item.Qty,
			Subtotal:  product.Price * item.Qty,
		})
	}
	for _, it := range order.Items {
		order.Subtotal += it.Subtotal
	}
	order.Total = order.Subtotal + order.ShippingFee

	saved, err := s.orders.Create(order)
	if err != nil {
		return nil, fmt.Errorf("order service - Create: %w", err)
	}
	return saved, nil
}

func findVariant(p *domain.Product, id int) (domain.Variant, bool) {
	for _, v := range p.Variants {
		if v.ID == id {
			return v, true
		}
	}
	return domain.Variant{}, false
}

func (s *orderService) GetByID(id int) (*domain.Order, error) {
	if id <= 0 {
		return nil, invalid("id pesanan tidak valid")
	}
	return s.orders.FindByID(id)
}

func (s *orderService) List(status string) ([]domain.Order, error) {
	if status != "" && !domain.ValidOption(domain.OrderStatuses, status) {
		status = ""
	}
	return s.orders.List(status, 200)
}

func (s *orderService) UpdateStatus(id int, to string) error {
	if !domain.ValidOption(domain.OrderStatuses, to) {
		return invalid("status tidak dikenal")
	}
	return s.orders.UpdateStatus(id, to)
}

func (s *orderService) CancelExpired(now time.Time) (int, error) {
	return s.orders.CancelExpired(now.Add(-PendingOrderTTL))
}

func (s *orderService) Stats(now time.Time) (*domain.Stats, error) {
	return s.orders.Stats(now)
}

func normalize(req CreateOrderRequest) CreateOrderRequest {
	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.CustomerPhone = strings.TrimSpace(req.CustomerPhone)
	req.Address = strings.TrimSpace(req.Address)
	req.Note = strings.TrimSpace(req.Note)
	if req.DeliveryMethod == "" {
		req.DeliveryMethod = domain.DeliveryPickup
	}
	if req.PaymentMethod == "" {
		req.PaymentMethod = domain.PaymentCOD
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
	case req.DeliveryMethod != domain.DeliveryPickup && req.Address == "":
		return invalid("alamat wajib diisi")
	case utf8.RuneCountInString(req.Address) > maxAddressLen:
		return invalid("alamat maksimal %d karakter", maxAddressLen)
	case utf8.RuneCountInString(req.Note) > maxNoteLen:
		return invalid("catatan maksimal %d karakter", maxNoteLen)
	case req.DeliveryMethod != domain.DeliveryPickup &&
		req.DeliveryMethod != domain.DeliveryLocal &&
		req.DeliveryMethod != domain.DeliveryOutside:
		return invalid("metode pengiriman tidak dikenal")
	case req.PaymentMethod != domain.PaymentCOD && req.PaymentMethod != domain.PaymentTransfer:
		return invalid("metode pembayaran tidak dikenal")
	case req.PaymentMethod == domain.PaymentCOD && req.DeliveryMethod == domain.DeliveryOutside:
		return invalid("COD hanya untuk ambil di toko atau antar di sekitar toko")
	case len(req.Items) == 0:
		return invalid("pesanan harus berisi minimal 1 produk")
	case len(req.Items) > MaxItemsPerOrder:
		return invalid("pesanan maksimal %d baris produk", MaxItemsPerOrder)
	}
	for _, item := range req.Items {
		if item.Qty <= 0 || item.Qty > MaxQtyPerItem {
			return invalid("jumlah per produk harus 1–%d", MaxQtyPerItem)
		}
	}
	return nil
}

func invalid(format string, args ...any) error {
	return domain.NewError(domain.ErrInvalidInput, format, args...)
}
