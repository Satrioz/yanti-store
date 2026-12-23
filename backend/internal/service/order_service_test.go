package service

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Satrioz/yanti-store/internal/db"
	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
)

type fixture struct {
	orders   OrderService
	products ProductService
	store    StoreService
	catalog  CatalogService
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := repository.Seed(conn); err != nil {
		t.Fatal(err)
	}
	pr, sr := repository.NewProductRepository(conn), repository.NewStoreRepository(conn)
	cat := NewCatalogService(repository.NewCatalogRepository(conn))
	return fixture{
		orders:   NewOrderService(repository.NewOrderRepository(conn), pr, sr),
		products: NewProductService(pr, cat),
		store:    NewStoreService(sr, cat),
		catalog:  cat,
	}
}

// variantOf returns the first variant of a product that has at least min stock.
func (f fixture) variantOf(t *testing.T, productID, min int) domain.Variant {
	t.Helper()
	p, err := f.products.Get(productID)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range p.Variants {
		if v.Stock >= min {
			return v
		}
	}
	t.Fatalf("product %d has no variant with stock >= %d", productID, min)
	return domain.Variant{}
}

func (f fixture) stock(t *testing.T, productID, variantID int) int {
	t.Helper()
	p, err := f.products.Get(productID)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range p.Variants {
		if v.ID == variantID {
			return v.Stock
		}
	}
	t.Fatalf("variant %d not found", variantID)
	return 0
}

func (f fixture) request(t *testing.T) CreateOrderRequest {
	v1, v2 := f.variantOf(t, 1, 1), f.variantOf(t, 2, 1)
	return CreateOrderRequest{
		CustomerName:   "Siti",
		CustomerPhone:  "081234567890",
		Address:        "Desa Sidorejo, Lampung Timur",
		DeliveryMethod: domain.DeliveryPickup,
		PaymentMethod:  domain.PaymentCOD,
		Items: []OrderItemRequest{
			{ProductID: 1, VariantID: v1.ID, Qty: 1}, // 285.000
			{ProductID: 2, VariantID: v2.ID, Qty: 1}, // 89.000
		},
	}
}

func TestCreate_TotalsFromServerPrices(t *testing.T) {
	f := newFixture(t)
	o, err := f.orders.Create(f.request(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if o.Subtotal != 285000+89000 || o.Total != o.Subtotal || o.ShippingFee != 0 {
		t.Errorf("subtotal=%d fee=%d total=%d", o.Subtotal, o.ShippingFee, o.Total)
	}
	if o.ID != 1 || o.Status != domain.StatusPending {
		t.Errorf("got ID=%d Status=%q", o.ID, o.Status)
	}
	if o.Items[0].Color == "" || o.Items[0].Size == "" {
		t.Errorf("variant not copied onto item: %+v", o.Items[0])
	}
}

func TestCreate_ShippingZoneAddsFee(t *testing.T) {
	f := newFixture(t)
	info, _ := f.store.Info()
	var zone domain.ShippingZone
	for _, z := range info.Zones {
		if z.Fee > 0 {
			zone = z
		}
	}
	req := f.request(t)
	req.DeliveryMethod, req.ZoneID = domain.DeliveryLocal, zone.ID

	o, err := f.orders.Create(req)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if o.ShippingFee != zone.Fee || o.Total != o.Subtotal+zone.Fee || o.ZoneName != zone.Name {
		t.Errorf("fee=%d total=%d zone=%q", o.ShippingFee, o.Total, o.ZoneName)
	}

	req.ZoneID = 9999
	if _, err := f.orders.Create(req); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("unknown zone: err = %v", err)
	}
}

func TestCreate_ReservesAndCancelReturnsStock(t *testing.T) {
	f := newFixture(t)
	req := f.request(t)
	v := req.Items[0].VariantID
	before := f.stock(t, 1, v)

	o, err := f.orders.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.stock(t, 1, v); got != before-1 {
		t.Fatalf("after order stock = %d, want %d", got, before-1)
	}
	if err := f.orders.UpdateStatus(o.ID, domain.StatusCancelled); err != nil {
		t.Fatal(err)
	}
	if got := f.stock(t, 1, v); got != before {
		t.Errorf("after cancel stock = %d, want %d", got, before)
	}
}

func TestCreate_InsufficientStockChangesNothing(t *testing.T) {
	f := newFixture(t)
	req := f.request(t)
	v1 := req.Items[0].VariantID
	low := f.variantOf(t, 20, 1) // product 20 has very little stock
	req.Items = append(req.Items, OrderItemRequest{ProductID: 20, VariantID: low.ID, Qty: low.Stock + 1})
	before := f.stock(t, 1, v1)

	_, err := f.orders.Create(req)
	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Fatalf("err = %v, want ErrInsufficientStock", err)
	}
	if f.stock(t, 1, v1) != before || f.stock(t, 20, low.ID) != low.Stock {
		t.Error("stock changed after a failed order")
	}
}

func TestCreate_MergesRepeatedVariant(t *testing.T) {
	f := newFixture(t)
	v := f.variantOf(t, 1, 2)
	req := f.request(t)
	req.Items = []OrderItemRequest{{ProductID: 1, VariantID: v.ID, Qty: 1}, {ProductID: 1, VariantID: v.ID, Qty: 1}}
	o, err := f.orders.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Items) != 1 || o.Items[0].Qty != 2 {
		t.Errorf("items = %+v", o.Items)
	}
}

func TestCreate_ConcurrentOrdersNeverOversell(t *testing.T) {
	f := newFixture(t)
	v := f.variantOf(t, 1, 1)
	req := f.request(t)
	req.Items = []OrderItemRequest{{ProductID: 1, VariantID: v.ID, Qty: 1}}

	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < v.Stock+5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := f.orders.Create(req); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != v.Stock || f.stock(t, 1, v.ID) != 0 {
		t.Errorf("succeeded=%d (stock was %d), stock now %d", ok, v.Stock, f.stock(t, 1, v.ID))
	}
}

func TestCreate_Validation(t *testing.T) {
	cases := map[string]func(*CreateOrderRequest){
		"empty name":      func(r *CreateOrderRequest) { r.CustomerName = "   " },
		"phone letters":   func(r *CreateOrderRequest) { r.CustomerPhone = "08abc4567890" },
		"phone too short": func(r *CreateOrderRequest) { r.CustomerPhone = "0812" },
		"delivery no addr": func(r *CreateOrderRequest) {
			r.DeliveryMethod = domain.DeliveryOutside
			r.PaymentMethod = domain.PaymentTransfer
			r.Address = ""
		},
		"cod outside": func(r *CreateOrderRequest) {
			r.DeliveryMethod = domain.DeliveryOutside
			r.PaymentMethod = domain.PaymentCOD
		},
		"bad delivery":     func(r *CreateOrderRequest) { r.DeliveryMethod = "kapal" },
		"bad payment":      func(r *CreateOrderRequest) { r.PaymentMethod = "kripto" },
		"no items":         func(r *CreateOrderRequest) { r.Items = nil },
		"qty zero":         func(r *CreateOrderRequest) { r.Items[0].Qty = 0 },
		"qty over max":     func(r *CreateOrderRequest) { r.Items[0].Qty = MaxQtyPerItem + 1 },
		"unknown product":  func(r *CreateOrderRequest) { r.Items[0].ProductID = 9999 },
		"variant of other": func(r *CreateOrderRequest) { r.Items[0].VariantID = r.Items[1].VariantID },
		"too many lines": func(r *CreateOrderRequest) {
			r.Items = make([]OrderItemRequest, MaxItemsPerOrder+1)
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			req := f.request(t)
			mutate(&req)
			if _, err := f.orders.Create(req); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestCreate_ArchivedProductRejected(t *testing.T) {
	f := newFixture(t)
	if err := f.products.SetActive(1, false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.orders.Create(f.request(t)); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
}

func TestPickupAllowsEmptyAddress(t *testing.T) {
	f := newFixture(t)
	req := f.request(t)
	req.Address = ""
	if _, err := f.orders.Create(req); err != nil {
		t.Fatalf("pickup without address: %v", err)
	}
}

func TestStatusTransitions(t *testing.T) {
	f := newFixture(t)
	o, err := f.orders.Create(f.request(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.orders.UpdateStatus(o.ID, domain.StatusDone); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("menunggu → selesai: err = %v, want invalid", err)
	}
	for _, s := range []string{domain.StatusConfirmed, domain.StatusShipped, domain.StatusDone} {
		if err := f.orders.UpdateStatus(o.ID, s); err != nil {
			t.Fatalf("→ %s: %v", s, err)
		}
	}
	if err := f.orders.UpdateStatus(o.ID, domain.StatusCancelled); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("selesai → batal: err = %v, want invalid", err)
	}
}

func TestCancelExpired(t *testing.T) {
	f := newFixture(t)
	req := f.request(t)
	v := req.Items[0].VariantID
	before := f.stock(t, 1, v)
	old, _ := f.orders.Create(req)
	confirmed, _ := f.orders.Create(req)
	f.orders.UpdateStatus(confirmed.ID, domain.StatusConfirmed)

	// Nothing expires yet.
	if n, err := f.orders.CancelExpired(time.Now()); err != nil || n != 0 {
		t.Fatalf("now: n=%d err=%v", n, err)
	}
	// 25 hours later only the pending order is cancelled.
	n, err := f.orders.CancelExpired(time.Now().Add(25 * time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("later: n=%d err=%v", n, err)
	}
	got, _ := f.orders.GetByID(old.ID)
	if got.Status != domain.StatusCancelled {
		t.Errorf("old order status = %s", got.Status)
	}
	if s := f.stock(t, 1, v); s != before-1 {
		t.Errorf("stock = %d, want %d (only the confirmed order holds stock)", s, before-1)
	}
}

func TestStats(t *testing.T) {
	f := newFixture(t)
	o, _ := f.orders.Create(f.request(t))
	f.orders.Create(f.request(t)) // stays pending: not revenue
	f.orders.UpdateStatus(o.ID, domain.StatusConfirmed)

	s, err := f.orders.Stats(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if s.MonthRevenue != o.Total || s.MonthOrders != 1 {
		t.Errorf("revenue=%d orders=%d, want %d 1", s.MonthRevenue, s.MonthOrders, o.Total)
	}
	if s.CountByStatus[domain.StatusPending] != 1 || len(s.Monthly) != 6 || len(s.TopProducts) != 2 {
		t.Errorf("stats = %+v", s)
	}
}
