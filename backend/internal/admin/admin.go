// Package admin is the store owner's web panel: server-rendered HTML
// (html/template escapes everything), plain forms, no JS framework.
package admin

import (
	"context"
	"crypto/subtle"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/handler"
	"github.com/Satrioz/yanti-store/internal/repository"
	"github.com/Satrioz/yanti-store/internal/service"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

const (
	cookieName   = "yanti_admin"
	maxFormBytes = service.MaxUploadBytes + 1<<20
)

// Handler serves /admin.
type Handler struct {
	auth       service.AuthService
	products   service.ProductService
	orders     service.OrderService
	store      service.StoreService
	catalog    service.CatalogService
	images     *service.ImageService
	secure     bool // Secure cookie flag (HTTPS)
	trustProxy bool
	pages      map[string]*template.Template
	backup     func() error
}

// Config holds the admin handler's dependencies.
type Config struct {
	Auth         service.AuthService
	Products     service.ProductService
	Orders       service.OrderService
	Store        service.StoreService
	Catalog      service.CatalogService
	Images       *service.ImageService
	Backup       func() error // copies the database before a mass delete
	SecureCookie bool
	TrustProxy   bool
}

// New creates the admin handler and parses its templates.
func New(c Config) *Handler {
	h := &Handler{
		auth: c.Auth, products: c.Products, orders: c.Orders, store: c.Store, catalog: c.Catalog,
		images: c.Images, backup: c.Backup, secure: c.SecureCookie, trustProxy: c.TrustProxy,
		pages: map[string]*template.Template{},
	}
	funcs := template.FuncMap{
		"rupiah":        domain.FormatRupiah,
		"statusLabel":   domain.StatusLabel,
		"orderStatus":   orderStatusLabel,
		"deliveryLabel": domain.DeliveryLabel,
		"paymentLabel":  domain.PaymentLabel,
		"nextStatuses":  domain.NextStatuses,
		"variantLabel":  func(c, s string) string { return domain.Variant{Color: c, Size: s}.Label() },
		"datetime":      func(t time.Time) string { return t.In(domain.WIB).Format("02/01/2006 15:04") },
		"waChat":        waChatLink,
		"waPreview":     waPreview,
		"payBy":         payBy,
		"expiresAt":     expiresAt,
		"pct": func(v, max int) int {
			if max <= 0 {
				return 0
			}
			return v * 100 / max
		},
		"monthLabel": monthLabel,
		"monthName":  monthName,
		"add":        func(a, b int) int { return a + b },
		"join":       strings.Join,
		"icon":       icon,
	}
	pages, _ := fs.Glob(templateFS, "templates/*.html")
	for _, p := range pages {
		name := strings.TrimSuffix(strings.TrimPrefix(p, "templates/"), ".html")
		if name == "layout" {
			continue
		}
		h.pages[name] = template.Must(template.New("layout.html").Funcs(funcs).
			ParseFS(templateFS, "templates/layout.html", p))
	}
	return h
}

// Register mounts every admin route on mux.
func (h *Handler) Register(mux *http.ServeMux) {
	static, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /admin/static/", http.StripPrefix("/admin/static/", http.FileServerFS(static)))

	mux.HandleFunc("GET /admin/login", noStore(h.loginPage))
	mux.HandleFunc("POST /admin/login", noStore(h.login))
	mux.HandleFunc("POST /admin/logout", h.authed(h.logout))

	// Temporary redirect: a cached 301 would outlive changes to these routes.
	mux.HandleFunc("GET /admin", noStore(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/", http.StatusFound)
	}))
	mux.HandleFunc("GET /admin/{$}", h.authed(h.dashboard))

	mux.HandleFunc("GET /admin/orders", h.authed(h.orderList))
	mux.HandleFunc("GET /admin/orders.csv", h.authed(h.orderCSV))
	mux.HandleFunc("POST /admin/orders/delete-all", h.authed(h.ordersDeleteAll))
	mux.HandleFunc("GET /admin/orders/{id}", h.authed(h.orderDetail))
	mux.HandleFunc("POST /admin/orders/{id}/status", h.authed(h.orderStatus))

	mux.HandleFunc("GET /admin/products", h.authed(h.productList))
	mux.HandleFunc("GET /admin/products/new", h.authed(h.productNew))
	mux.HandleFunc("POST /admin/products/new", h.authed(h.productSave))
	mux.HandleFunc("GET /admin/products/{id}", h.authed(h.productEdit))
	mux.HandleFunc("POST /admin/products/{id}", h.authed(h.productSave))
	mux.HandleFunc("POST /admin/products/{id}/archive", h.authed(h.productArchive(false)))
	mux.HandleFunc("POST /admin/products/{id}/restore", h.authed(h.productArchive(true)))

	mux.HandleFunc("GET /admin/catalog", h.authed(h.catalogPage))
	mux.HandleFunc("POST /admin/brands", h.authed(h.brandAdd))
	mux.HandleFunc("POST /admin/brands/{id}", h.authed(h.brandUpdate))
	mux.HandleFunc("POST /admin/brands/{id}/delete", h.authed(h.brandDelete))
	mux.HandleFunc("POST /admin/categories", h.authed(h.categoryAdd))
	mux.HandleFunc("POST /admin/categories/{id}", h.authed(h.categoryUpdate))
	mux.HandleFunc("POST /admin/categories/{id}/delete", h.authed(h.categoryDelete))

	mux.HandleFunc("GET /admin/settings", h.authed(h.settingsPage))
	mux.HandleFunc("POST /admin/settings", h.authed(h.settingsSave))
	mux.HandleFunc("POST /admin/zones", h.authed(h.zoneAdd))
	mux.HandleFunc("POST /admin/zones/{id}/delete", h.authed(h.zoneDelete))
	mux.HandleFunc("POST /admin/password", h.authed(h.passwordChange))
}

// ── Auth middleware ───────────────────────────────────────────────────────

type ctxKey struct{}

// noStore keeps browsers from caching admin pages, so a stale copy is never
// shown in place of the login page.
func noStore(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next(w, r)
	}
}

func sessionFrom(r *http.Request) *repository.Session {
	s, _ := r.Context().Value(ctxKey{}).(*repository.Session)
	return s
}

// authed requires a valid session; POSTs also need a matching CSRF token
// and same-origin Origin header.
func (h *Handler) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var token string
		if c, err := r.Cookie(cookieName); err == nil {
			token = c.Value
		}
		sess, err := h.auth.Authenticate(token)
		if err != nil {
			h.serverError(w, err)
			return
		}
		if sess == nil {
			if r.Method == http.MethodGet {
				http.Redirect(w, r, "/admin/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
				return
			}
			http.Error(w, "Sesi berakhir, silakan login lagi.", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			if !sameOrigin(r) {
				http.Error(w, "Permintaan ditolak (origin berbeda).", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
			var perr error
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				perr = r.ParseMultipartForm(1 << 20)
			} else {
				perr = r.ParseForm()
			}
			if perr != nil {
				http.Error(w, "Data terlalu besar atau rusak (foto maksimal 10 MB).", http.StatusBadRequest)
				return
			}
			if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRFToken)) != 1 {
				http.Error(w, "Formulir kedaluwarsa. Muat ulang halaman lalu coba lagi.", http.StatusForbidden)
				return
			}
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, sess)))
	}
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || origin == "null" {
		return origin == "" // old browsers send none; "null" is suspicious
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host == r.Host
}

// ── Rendering ─────────────────────────────────────────────────────────────

type pageData struct {
	Title   string
	Nav     string
	Session *repository.Session
	Flash   string
	Error   string
	Warn    []string
	Data    any
}

var flashText = map[string]string{
	"saved":          "Perubahan disimpan.",
	"created":        "Produk ditambahkan.",
	"archived":       "Produk diarsipkan (tidak tampil di toko).",
	"restored":       "Produk ditampilkan lagi di toko.",
	"status":         "Status pesanan diperbarui.",
	"orders-deleted": "Semua pesanan dihapus. Pesanan berikutnya mulai dari #1.",
	"zone":           "Zona pengiriman diperbarui.",
	"brand":          "Brand diperbarui.",
	"brand-deleted":  "Brand dihapus.",
	"category":       "Kategori diperbarui.",
	"password":       "Password diganti. Perangkat lain sudah dikeluarkan.",
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, name string, d pageData) {
	d.Session = sessionFrom(r)
	if d.Flash == "" {
		d.Flash = flashText[r.URL.Query().Get("ok")]
	}
	if d.Error == "" {
		d.Error = r.URL.Query().Get("err")
	}
	if d.Session != nil {
		if info, err := h.store.Info(); err == nil && info.WANumber == domain.PlaceholderWA {
			d.Warn = append(d.Warn, "Nomor WhatsApp toko masih nomor contoh. Ganti di menu Pengaturan supaya pesanan sampai ke HP Anda.")
		}
	}
	t, ok := h.pages[name]
	if !ok {
		h.serverError(w, fmt.Errorf("unknown page %q", name))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(w, d); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

func (h *Handler) serverError(w http.ResponseWriter, err error) {
	log.Printf("admin error: %v", err)
	http.Error(w, "Terjadi kesalahan di server.", http.StatusInternalServerError)
}

// userError returns the customer-facing message of a domain error, or "".
func userError(err error) string {
	var de *domain.Error
	if errors.As(err, &de) {
		return de.Msg
	}
	return ""
}

// back redirects to path with ?ok= or ?err= set.
func back(w http.ResponseWriter, r *http.Request, path string, err error, okKey string) {
	q := url.Values{}
	if err != nil {
		msg := userError(err)
		if msg == "" {
			log.Printf("admin error: %v", err)
			msg = "Terjadi kesalahan di server."
		}
		q.Set("err", msg)
	} else if okKey != "" {
		q.Set("ok", okKey)
	}
	// The query must come before a #fragment, or the browser treats it as
	// part of the fragment and the message never shows.
	path, frag, _ := strings.Cut(path, "#")
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	if frag != "" {
		path += "#" + frag
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func waChatLink(phone, text string) string {
	return "https://wa.me/" + service.NormalizeWA(phone) + "?text=" + url.QueryEscape(text)
}

var monthNames = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

func monthLabel(ym string) string {
	t, err := time.Parse("2006-01", ym)
	if err != nil {
		return ym
	}
	return monthNames[t.Month()-1]
}

// monthName is monthLabel with the year: "Des 2026".
func monthName(ym string) string {
	if !isMonth(ym) {
		return ym
	}
	return monthLabel(ym) + " " + ym[:4]
}

// ── Login ─────────────────────────────────────────────────────────────────

func (h *Handler) loginPage(w http.ResponseWriter, r *http.Request) {
	has, err := h.auth.HasAdmin()
	if err != nil {
		h.serverError(w, err)
		return
	}
	d := pageData{Title: "Masuk", Data: map[string]any{"NoAdmin": !has, "Next": safeNext(r.URL.Query().Get("next"))}}
	h.render(w, r, "login", d)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil || !sameOrigin(r) {
		http.Error(w, "Permintaan tidak valid.", http.StatusBadRequest)
		return
	}
	next := safeNext(r.PostFormValue("next"))
	token, err := h.auth.Login(r.PostFormValue("username"), r.PostFormValue("password"),
		handler.ClientIP(r, h.trustProxy))
	if err != nil {
		msg := userError(err)
		if msg == "" {
			h.serverError(w, err)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		h.render(w, r, "login", pageData{Title: "Masuk", Error: msg, Data: map[string]any{"Next": next}})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/admin",
		MaxAge: int(service.SessionTTL.Seconds()), HttpOnly: true, Secure: h.secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// safeNext only allows redirects within /admin/.
func safeNext(next string) string {
	if strings.HasPrefix(next, "/admin/") && !strings.HasPrefix(next, "//") && !strings.Contains(next, `\`) {
		return next
	}
	return "/admin/"
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		h.auth.Logout(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/admin", MaxAge: -1,
		HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}
