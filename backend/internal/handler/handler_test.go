package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Satrioz/yanti-store/internal/db"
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
	last := 0
	for i := 0; i < 11; i++ {
		res, err := http.Post(srv.URL+"/api/v1/orders", "application/json", strings.NewReader(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		last = res.StatusCode
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("11th order: %d, want 429", last)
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
