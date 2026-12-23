package service

import (
	"errors"
	"testing"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
)

func newTestService(t *testing.T) (OrderService, repository.ProductRepository) {
	t.Helper()
	products := repository.NewProductRepository()
	return NewOrderService(repository.NewOrderRepository(), products), products
}

func validRequest() CreateOrderRequest {
	return CreateOrderRequest{
		CustomerName:  "Siti",
		CustomerPhone: "081234567890",
		Address:       "Desa Sidorejo, Lampung Timur",
		Items: []OrderItemRequest{
			{ProductID: 1, Color: "Hitam", Size: "M", Qty: 2},        // 285.000
			{ProductID: 2, Color: "Navy", Size: "Free Size", Qty: 1}, // 89.000
		},
	}
}

func stockOf(t *testing.T, repo repository.ProductRepository, id int) int {
	t.Helper()
	p, err := repo.FindByID(id)
	if err != nil {
		t.Fatalf("FindByID(%d): %v", id, err)
	}
	return p.Stock
}

func TestCreate_ComputesTotalFromServerPrices(t *testing.T) {
	svc, _ := newTestService(t)

	order, err := svc.Create(validRequest())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if want := 285000*2 + 89000; order.Total != want {
		t.Errorf("Total = %d, want %d", order.Total, want)
	}
	if order.ID != 1 || order.Status != "pending" {
		t.Errorf("got ID=%d Status=%q, want 1 pending", order.ID, order.Status)
	}
	if order.Items[0].Subtotal != 570000 {
		t.Errorf("Subtotal = %d, want 570000", order.Items[0].Subtotal)
	}
}

func TestCreate_DecrementsStock(t *testing.T) {
	svc, products := newTestService(t)
	before := stockOf(t, products, 1)

	if _, err := svc.Create(validRequest()); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got := stockOf(t, products, 1); got != before-2 {
		t.Errorf("stock = %d, want %d", got, before-2)
	}
}

func TestCreate_InsufficientStockChangesNothing(t *testing.T) {
	svc, products := newTestService(t)
	req := validRequest()
	// Product 20 has stock 2; two variants of it ask for 3 in total.
	req.Items = []OrderItemRequest{
		{ProductID: 1, Qty: 1},
		{ProductID: 20, Size: "4-5 Th", Qty: 2},
		{ProductID: 20, Size: "6-7 Th", Qty: 1},
	}
	before1, before20 := stockOf(t, products, 1), stockOf(t, products, 20)

	_, err := svc.Create(req)
	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Fatalf("err = %v, want ErrInsufficientStock", err)
	}
	if stockOf(t, products, 1) != before1 || stockOf(t, products, 20) != before20 {
		t.Error("stock changed after a failed order")
	}
}

func TestCreate_Validation(t *testing.T) {
	cases := map[string]func(*CreateOrderRequest){
		"empty name":      func(r *CreateOrderRequest) { r.CustomerName = "   " },
		"empty phone":     func(r *CreateOrderRequest) { r.CustomerPhone = "" },
		"phone letters":   func(r *CreateOrderRequest) { r.CustomerPhone = "08abc4567890" },
		"phone too short": func(r *CreateOrderRequest) { r.CustomerPhone = "0812" },
		"empty address":   func(r *CreateOrderRequest) { r.Address = "" },
		"no items":        func(r *CreateOrderRequest) { r.Items = nil },
		"qty zero":        func(r *CreateOrderRequest) { r.Items[0].Qty = 0 },
		"qty negative":    func(r *CreateOrderRequest) { r.Items[0].Qty = -1 },
		"qty over max":    func(r *CreateOrderRequest) { r.Items[0].Qty = MaxQtyPerItem + 1 },
		"unknown product": func(r *CreateOrderRequest) { r.Items[0].ProductID = 9999 },
		"too many lines": func(r *CreateOrderRequest) {
			r.Items = make([]OrderItemRequest, MaxItemsPerOrder+1)
			for i := range r.Items {
				r.Items[i] = OrderItemRequest{ProductID: 1, Qty: 1}
			}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			svc, _ := newTestService(t)
			req := validRequest()
			mutate(&req)

			_, err := svc.Create(req)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestGetByID(t *testing.T) {
	svc, _ := newTestService(t)
	created, err := svc.Create(validRequest())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := svc.GetByID(created.ID)
	if err != nil || got.CustomerName != "Siti" {
		t.Fatalf("GetByID = %+v, %v", got, err)
	}
	if _, err := svc.GetByID(999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("missing order: err = %v, want ErrNotFound", err)
	}
}
