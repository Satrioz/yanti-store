package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Satrioz/yanti-store/internal/repository"
	"github.com/Satrioz/yanti-store/internal/service"
)

func newTestMux(token string) *http.ServeMux {
	products := repository.NewProductRepository()
	h := NewOrderHandler(service.NewOrderService(repository.NewOrderRepository(), products))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/orders", h.Create)
	mux.HandleFunc("GET /api/v1/orders/{id}", RequireToken(token, h.GetByID))
	return mux
}

func do(mux http.Handler, method, path, body, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

const validOrder = `{"customer_name":"Siti","customer_phone":"081234567890",
	"address":"Sidorejo","items":[{"product_id":1,"qty":1}]}`

func TestCreateOrder_StatusCodes(t *testing.T) {
	cases := []struct {
		name string
		body string
		want int
	}{
		{"valid", validOrder, http.StatusCreated},
		{"bad json", `{`, http.StatusBadRequest},
		{"validation", `{"customer_name":"","items":[]}`, http.StatusBadRequest},
		{"out of stock", `{"customer_name":"Siti","customer_phone":"081234567890",
			"address":"x","items":[{"product_id":20,"qty":3}]}`, http.StatusConflict},
		{"too large", `{"note":"` + strings.Repeat("a", maxOrderBodyBytes) + `"}`,
			http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(newTestMux("secret"), http.MethodPost, "/api/v1/orders", c.body, "")
			if rec.Code != c.want {
				t.Errorf("status = %d, want %d (body %s)", rec.Code, c.want, rec.Body)
			}
		})
	}
}

func TestGetOrder_RequiresToken(t *testing.T) {
	mux := newTestMux("secret")
	if rec := do(mux, http.MethodPost, "/api/v1/orders", validOrder, ""); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}

	cases := map[string]struct {
		auth string
		want int
	}{
		"no token":    {"", http.StatusUnauthorized},
		"wrong token": {"Bearer nope", http.StatusUnauthorized},
		"good token":  {"Bearer secret", http.StatusOK},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if rec := do(mux, http.MethodGet, "/api/v1/orders/1", "", c.auth); rec.Code != c.want {
				t.Errorf("status = %d, want %d", rec.Code, c.want)
			}
		})
	}
}
