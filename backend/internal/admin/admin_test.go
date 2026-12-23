package admin

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Satrioz/yanti-store/internal/db"
	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
	"github.com/Satrioz/yanti-store/internal/service"
)

type env struct {
	srv      *httptest.Server
	client   *http.Client
	products service.ProductService
	orders   service.OrderService
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	conn, err := db.Open(filepath.Join(dir, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := repository.Seed(conn); err != nil {
		t.Fatal(err)
	}
	pr, sr := repository.NewProductRepository(conn), repository.NewStoreRepository(conn)
	auth := service.NewAuthService(repository.NewAdminRepository(conn))
	if _, err := auth.EnsureAdmin("admin", "rahasia123"); err != nil {
		t.Fatal(err)
	}
	e := &env{
		products: service.NewProductService(pr),
		orders:   service.NewOrderService(repository.NewOrderRepository(conn), pr, sr),
	}
	mux := http.NewServeMux()
	New(Config{Auth: auth, Products: e.products, Orders: e.orders, Store: service.NewStoreService(sr),
		Images: service.NewImageService(filepath.Join(dir, "uploads"), "/uploads")}).Register(mux)
	e.srv = httptest.NewServer(mux)
	t.Cleanup(e.srv.Close)
	jar, _ := cookiejar.New(nil)
	e.client = &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return e
}

func (e *env) get(t *testing.T, path string) (*http.Response, string) {
	t.Helper()
	res, err := e.client.Get(e.srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, string(body)
}

func (e *env) post(t *testing.T, path string, form url.Values) *http.Response {
	t.Helper()
	res, err := e.client.PostForm(e.srv.URL+path, form)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res
}

var csrfRe = regexp.MustCompile(`name="csrf" value="([^"]+)"`)

func (e *env) login(t *testing.T) string {
	t.Helper()
	res := e.post(t, "/admin/login", url.Values{"username": {"admin"}, "password": {"rahasia123"}})
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("login status %d", res.StatusCode)
	}
	_, body := e.get(t, "/admin/")
	m := csrfRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no csrf token on dashboard")
	}
	return m[1]
}

func TestRequiresLogin(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"/admin/", "/admin/orders", "/admin/products/1", "/admin/settings"} {
		res, _ := e.get(t, p)
		if res.StatusCode != http.StatusSeeOther || !strings.HasPrefix(res.Header.Get("Location"), "/admin/login") {
			t.Errorf("%s: status %d location %q", p, res.StatusCode, res.Header.Get("Location"))
		}
	}
	if res := e.post(t, "/admin/products/1/archive", url.Values{}); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("POST without session: %d", res.StatusCode)
	}
}

func TestWrongPassword(t *testing.T) {
	e := newEnv(t)
	res := e.post(t, "/admin/login", url.Values{"username": {"admin"}, "password": {"salah"}})
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", res.StatusCode)
	}
}

func TestCSRFRequired(t *testing.T) {
	e := newEnv(t)
	e.login(t)
	res := e.post(t, "/admin/products/1/archive", url.Values{"csrf": {"wrong"}})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.StatusCode)
	}
	if p, _ := e.products.Get(1); !p.Active {
		t.Fatal("product archived without a valid CSRF token")
	}
}

func TestArchiveAndRestore(t *testing.T) {
	e := newEnv(t)
	csrf := e.login(t)
	res := e.post(t, "/admin/products/1/archive", url.Values{"csrf": {csrf}})
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("archive status %d", res.StatusCode)
	}
	if p, _ := e.products.Get(1); p.Active {
		t.Fatal("not archived")
	}
	e.post(t, "/admin/products/1/restore", url.Values{"csrf": {csrf}})
	if p, _ := e.products.Get(1); !p.Active {
		t.Fatal("not restored")
	}
}

func TestCreateProductWithPhoto(t *testing.T) {
	e := newEnv(t)
	csrf := e.login(t)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range map[string]string{
		"csrf": csrf, "name": "Gamis <b>Uji</b>", "price": "150.000", "type": "fashion",
		"category": "wanita", "brand": "lainnya", "badge": "Baru", "emoji": "👗", "desc": "Tes",
	} {
		mw.WriteField(k, v)
	}
	for _, row := range [][4]string{{"", "Hitam", "M", "3"}, {"", "Hitam", "L", "2"}, {"", "", "", ""}} {
		mw.WriteField("v_id", row[0])
		mw.WriteField("v_color", row[1])
		mw.WriteField("v_size", row[2])
		mw.WriteField("v_stock", row[3])
	}
	fw, _ := mw.CreateFormFile("photo", "foto.png")
	png.Encode(fw, image.NewRGBA(image.Rect(0, 0, 50, 50)))
	mw.Close()

	req, _ := http.NewRequest("POST", e.srv.URL+"/admin/products/new", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	res, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("status %d", res.StatusCode)
	}
	loc := res.Header.Get("Location") // /admin/products/{id}?ok=created
	if !strings.Contains(loc, "ok=created") {
		t.Fatalf("location %q", loc)
	}

	all, _ := e.products.List(true)
	p := all[len(all)-1]
	if p.Name != "Gamis <b>Uji</b>" || p.Price != 150000 || p.Stock != 5 || len(p.Variants) != 2 || p.Image == "" {
		t.Fatalf("saved product = %+v", p)
	}

	// The edit page escapes the name.
	_, page := e.get(t, loc)
	if strings.Contains(page, "<b>Uji</b>") || !strings.Contains(page, "&lt;b&gt;Uji&lt;/b&gt;") {
		t.Error("product name not escaped on edit page")
	}
}

func TestOrderStatusFlow(t *testing.T) {
	e := newEnv(t)
	csrf := e.login(t)
	p, _ := e.products.Get(1)
	o, err := e.orders.Create(service.CreateOrderRequest{
		CustomerName: "Siti", CustomerPhone: "081234567890", Address: "x",
		DeliveryMethod: domain.DeliveryPickup, PaymentMethod: domain.PaymentCOD,
		Items: []service.OrderItemRequest{{ProductID: 1, VariantID: p.Variants[0].ID, Qty: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, page := e.get(t, "/admin/orders/1")
	if !strings.Contains(page, "Konfirmasi pesanan") || !strings.Contains(page, "wa.me/6281234567890") {
		t.Error("order page missing confirm button or WA link")
	}

	e.post(t, "/admin/orders/1/status", url.Values{"csrf": {csrf}, "status": {"dikonfirmasi"}})
	got, _ := e.orders.GetByID(o.ID)
	if got.Status != domain.StatusConfirmed {
		t.Fatalf("status = %s", got.Status)
	}
	res := e.post(t, "/admin/orders/1/status", url.Values{"csrf": {csrf}, "status": {"selesai"}})
	if !strings.Contains(res.Header.Get("Location"), "err=") {
		t.Error("invalid transition not reported")
	}
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"/admin/orders":     "/admin/orders",
		"//evil.com/admin/": "/admin/",
		"https://evil.com":  "/admin/",
		"/admin/\\evil":     "/admin/",
		"":                  "/admin/",
	} {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}
