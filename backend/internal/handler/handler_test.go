package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Satrioz/yanti-store/internal/db"
	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
	"github.com/Satrioz/yanti-store/internal/service"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	conn, err := db.Open(filepath.Join(dir, "h.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := repository.Seed(conn); err != nil {
		t.Fatal(err)
	}
	front := filepath.Join(dir, "front")
	os.MkdirAll(filepath.Join(front, "assets"), 0o755)
	os.WriteFile(filepath.Join(front, "shop.html"), []byte(
		"<!doctype html><html><head><title>Toko</title></head><body>shop</body></html>"), 0o644)
	os.WriteFile(filepath.Join(front, ".env"), []byte("SECRET=1"), 0o644)

	pr, sr := repository.NewProductRepository(conn), repository.NewStoreRepository(conn)
	cat := service.NewCatalogService(repository.NewCatalogRepository(conn))
	ps, ss := service.NewProductService(pr, cat), service.NewStoreService(sr, cat)
	orderSvc := service.NewOrderService(repository.NewOrderRepository(conn), pr, sr)
	web := NewWebHandler(front, filepath.Join(dir, "up"), "https://toko.test", ps, ss)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/products/{id}", NewProductHandler(ps).GetByID)
	mux.HandleFunc("GET /api/v1/store", NewStoreHandler(ss).Info)
	mux.HandleFunc("POST /api/v1/orders", NewOrderHandler(orderSvc, false).Create)
	mux.HandleFunc("GET /produk/{id}", web.ProductPage)
	mux.Handle("GET /", web.Static())
	srv := httptest.NewServer(WithSecurityHeaders(mux))
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestProductPageHasOpenGraph(t *testing.T) {
	srv := newTestServer(t)
	code, body := get(t, srv.URL+"/produk/1")
	if code != 200 {
		t.Fatalf("status %d", code)
	}
	for _, want := range []string{
		`<base href="/" />`,
		`property="og:title" content="Gamis Rabbani Syar&#39;i Premium | Yanti Store"`,
		`content="https://toko.test/produk/1"`,
		`Rp 285.000`,
		`<title>Gamis Rabbani Syar&#39;i Premium | Yanti Store</title>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s", want)
		}
	}
	if code, _ := get(t, srv.URL+"/produk/abc"); code != 404 {
		t.Errorf("/produk/abc: %d", code)
	}
}

func TestStaticHidesDotfilesAndListings(t *testing.T) {
	srv := newTestServer(t)
	if code, _ := get(t, srv.URL+"/.env"); code != 404 {
		t.Errorf("/.env: %d", code)
	}
	if code, _ := get(t, srv.URL+"/assets/"); code != 404 {
		t.Errorf("/assets/ listing: %d", code)
	}
	if code, body := get(t, srv.URL+"/shop.html"); code != 200 || !strings.Contains(body, "shop") {
		t.Errorf("/shop.html: %d", code)
	}
}

func TestStoreInfo(t *testing.T) {
	srv := newTestServer(t)
	code, body := get(t, srv.URL+"/api/v1/store")
	if code != 200 || !strings.Contains(body, `"wa_number"`) || !strings.Contains(body, `"zones":[{`) {
		t.Fatalf("%d %s", code, body)
	}
}

func TestOrderRateLimit(t *testing.T) {
	srv := newTestServer(t)
	post := func(body string) int {
		res, err := http.Post(srv.URL+"/api/v1/orders", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	// Rejected orders don't use up the limit.
	for i := 0; i < 40; i++ {
		if code := post(`{}`); code != http.StatusBadRequest {
			t.Fatalf("invalid order %d: %d, want 400", i+1, code)
		}
	}
	for id := 1; id <= 31; id++ { // one of each product, so stock never runs out
		_, body := get(t, fmt.Sprintf("%s/api/v1/products/%d", srv.URL, id))
		var p struct{ Data domain.Product }
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			t.Fatal(err)
		}
		v := slices.IndexFunc(p.Data.Variants, func(v domain.Variant) bool { return v.Stock > 0 })
		if v < 0 {
			t.Fatalf("product %d is sold out", id)
		}
		code := post(fmt.Sprintf(`{"customer_name":"Siti","customer_phone":"081234567890","delivery_method":"ambil",
			"payment_method":"cod","items":[{"product_id":%d,"variant_id":%d,"qty":1}]}`, id, p.Data.Variants[v].ID))
		want := http.StatusCreated
		if id == 31 {
			want = http.StatusTooManyRequests
		}
		if code != want {
			t.Fatalf("order %d: %d, want %d", id, code, want)
		}
	}
}

func TestErrorMapping(t *testing.T) {
	srv := newTestServer(t)
	if code, body := get(t, srv.URL+"/api/v1/products/999"); code != 404 || !strings.Contains(body, "tidak ditemukan") {
		t.Errorf("%d %s", code, body)
	}
	res, _ := http.Post(srv.URL+"/api/v1/orders", "application/json", strings.NewReader(`{`))
	if res.StatusCode != 400 {
		t.Errorf("bad json: %d", res.StatusCode)
	}
	res.Body.Close()
}
