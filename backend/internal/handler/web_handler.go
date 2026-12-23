package handler

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/service"
)

// WebHandler serves the shop's static files, uploaded photos, and the
// shareable /produk/{id} pages.
type WebHandler struct {
	frontendDir string
	uploadDir   string
	publicURL   string // e.g. https://yantistore.com, "" = derive from request
	products    service.ProductService
	store       service.StoreService
}

// NewWebHandler creates a WebHandler.
func NewWebHandler(frontendDir, uploadDir, publicURL string, products service.ProductService, store service.StoreService) *WebHandler {
	return &WebHandler{
		frontendDir: frontendDir,
		uploadDir:   uploadDir,
		publicURL:   strings.TrimSuffix(publicURL, "/"),
		products:    products,
		store:       store,
	}
}

// Static serves the frontend folder. Directory listings are disabled.
func (h *WebHandler) Static() http.Handler {
	fs := http.FileServer(noListFS{http.Dir(h.frontendDir)})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Files have no content hash in their names: always revalidate.
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})
}

// Uploads serves product photos. Names are random, so cache them forever.
func (h *WebHandler) Uploads() http.Handler {
	fs := http.StripPrefix("/uploads/", http.FileServer(noListFS{http.Dir(h.uploadDir)}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		fs.ServeHTTP(w, r)
	})
}

// noListFS refuses directories and dotfiles.
type noListFS struct{ fs http.FileSystem }

func (n noListFS) Open(name string) (http.File, error) {
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") {
			return nil, os.ErrNotExist
		}
	}
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	if st, err := f.Stat(); err == nil && st.IsDir() {
		index, err := n.fs.Open(strings.TrimSuffix(name, "/") + "/index.html")
		if err != nil {
			f.Close()
			return nil, os.ErrNotExist
		}
		index.Close()
	}
	return f, nil
}

var ogTemplate = template.Must(template.New("og").Parse(`<base href="/" />
    <meta property="og:type" content="product" />
    <meta property="og:site_name" content="{{.Store}}" />
    <meta property="og:title" content="{{.Title}}" />
    <meta property="og:description" content="{{.Desc}}" />
    <meta property="og:url" content="{{.URL}}" />
    <meta property="og:image" content="{{.Image}}" />
    <meta name="description" content="{{.Desc}}" />
    <link rel="canonical" href="{{.URL}}" />`))

// ProductPage handles GET /produk/{id}: the shop page with the product's
// Open Graph tags (so WhatsApp shows photo, name and price) and the product
// detail opened on load by the frontend.
func (h *WebHandler) ProductPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	p, err := h.products.GetByID(id)
	if err != nil {
		http.Redirect(w, r, "/shop.html", http.StatusFound)
		return
	}
	page, err := os.ReadFile(filepath.Join(h.frontendDir, "shop.html"))
	if err != nil {
		http.Error(w, "shop.html not found", http.StatusInternalServerError)
		return
	}

	storeName := "Yanti Store"
	if info, err := h.store.Info(); err == nil && info.Name != "" {
		storeName = info.Name
	}
	base := h.baseURL(r)
	image := base + "/assets/icons/icon-512.png"
	if p.Image != "" {
		image = base + p.Image
	}
	desc := fmt.Sprintf("%s — %s", domain.FormatRupiah(p.Price), p.Desc)
	if p.Stock == 0 {
		desc = "Stok habis. " + desc
	}

	var og bytes.Buffer
	if err := ogTemplate.Execute(&og, map[string]string{
		"Store": storeName,
		"Title": p.Name + " | " + storeName,
		"Desc":  truncate(desc, 200),
		"URL":   fmt.Sprintf("%s/produk/%d", base, p.ID),
		"Image": image,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	html := string(page)
	html = strings.Replace(html, "<head>", "<head>\n    "+og.String(), 1)
	if i, j := strings.Index(html, "<title>"), strings.Index(html, "</title>"); i >= 0 && j > i {
		html = html[:i+len("<title>")] + template.HTMLEscapeString(p.Name+" | "+storeName) + html[j:]
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write([]byte(html))
}

func (h *WebHandler) baseURL(r *http.Request) string {
	if h.publicURL != "" {
		return h.publicURL
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
