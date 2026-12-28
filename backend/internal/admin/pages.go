package admin

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
	"github.com/Satrioz/yanti-store/internal/service"
)

func pathInt(r *http.Request, name string) int {
	n, _ := strconv.Atoi(r.PathValue(name))
	return n
}

// ── Dashboard ─────────────────────────────────────────────────────────────

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := h.orders.Stats(time.Now())
	if err != nil {
		h.serverError(w, err)
		return
	}
	maxRevenue := 0
	var sales []domain.MonthRevenue
	for _, m := range stats.Monthly {
		maxRevenue = max(maxRevenue, m.Revenue)
		if m.Orders > 0 {
			sales = append([]domain.MonthRevenue{m}, sales...) // newest first
		}
	}
	h.render(w, r, "dashboard", pageData{Title: "Ringkasan", Nav: "dashboard", Data: map[string]any{
		"Stats":       stats,
		"MaxRevenue":  maxRevenue,
		"SalesMonths": sales,
		"Pending":     stats.CountByStatus[domain.StatusPending],
		"Confirmed":   stats.CountByStatus[domain.StatusConfirmed],
	}})
}

// ── Orders ────────────────────────────────────────────────────────────────

// Choices of the order filter; "" (any) is added by the template.
var (
	orderPeriods = []domain.Option{
		{Value: "hari", Label: "Hari ini"},
		{Value: "7", Label: "7 hari terakhir"},
		{Value: "30", Label: "30 hari terakhir"},
	}
	orderPayments = []domain.Option{
		{Value: domain.PaymentTransfer, Label: "Transfer / QRIS"},
		{Value: domain.PaymentCOD, Label: "COD"},
	}
	orderDeliveries = []domain.Option{
		{Value: domain.DeliveryPickup, Label: "Ambil di toko"},
		{Value: domain.DeliveryLocal, Label: "Diantar"},
		{Value: domain.DeliveryOutside, Label: "Luar daerah"},
	}
)

// isMonth reports whether a period is a month like "2026-12".
func isMonth(period string) bool {
	_, err := time.Parse("2006-01", period)
	return err == nil
}

// periodRange turns an orderPeriods value or a month into a time range, in
// store time. A zero time means no limit.
func periodRange(period string, now time.Time) (since, until time.Time) {
	y, m, d := now.In(domain.WIB).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, domain.WIB)
	switch period {
	case "hari":
		return today, until
	case "7":
		return today.AddDate(0, 0, -6), until
	case "30":
		return today.AddDate(0, 0, -29), until
	}
	if month, err := time.ParseInLocation("2006-01", period, domain.WIB); err == nil {
		return month, month.AddDate(0, 1, 0)
	}
	return since, until
}

// orderFilter reads the filter from the URL. Unknown values are dropped, so a
// mistyped link shows everything.
func orderFilter(r *http.Request) (f domain.OrderFilter, period string) {
	query := r.URL.Query()
	pick := func(key string, allowed []domain.Option) string {
		if v := query.Get(key); domain.ValidOption(allowed, v) {
			return v
		}
		return ""
	}
	q := []rune(strings.TrimSpace(query.Get("q")))
	f = domain.OrderFilter{
		Status:   pick("status", domain.OrderStatuses),
		Query:    string(q[:min(len(q), 100)]),
		Payment:  pick("bayar", orderPayments),
		Delivery: pick("kirim", orderDeliveries),
	}
	period = pick("waktu", orderPeriods)
	if v := query.Get("waktu"); isMonth(v) {
		period = v
	}
	f.Since, f.Until = periodRange(period, time.Now())
	return f, period
}

type statusTab struct {
	Label, URL string
	Count      int
	Active     bool
}

func (h *Handler) orderList(w http.ResponseWriter, r *http.Request) {
	f, period := orderFilter(r)
	orders, counts, err := h.orders.List(f)
	if err != nil {
		h.serverError(w, err)
		return
	}

	months, err := h.orders.Months()
	if err != nil {
		h.serverError(w, err)
		return
	}

	// Tabs and the download keep the other filters.
	link := func(path, status string) string {
		v := url.Values{}
		for key, val := range map[string]string{
			"status": status, "q": f.Query, "waktu": period, "bayar": f.Payment, "kirim": f.Delivery,
		} {
			if val != "" {
				v.Set(key, val)
			}
		}
		if len(v) == 0 {
			return path
		}
		return path + "?" + v.Encode()
	}
	all := 0
	tabs := []statusTab{{}}
	for _, s := range domain.OrderStatuses {
		all += counts[s.Value]
		tabs = append(tabs, statusTab{s.Label, link("/admin/orders", s.Value), counts[s.Value], f.Status == s.Value})
	}
	tabs[0] = statusTab{"Semua", link("/admin/orders", ""), all, f.Status == ""}

	h.render(w, r, "orders", pageData{Title: "Pesanan", Nav: "orders", Data: map[string]any{
		"Orders":     orders,
		"Tabs":       tabs,
		"Filter":     f,
		"Filtered":   f.Query != "" || period != "" || f.Payment != "" || f.Delivery != "",
		"Period":     period,
		"Periods":    orderPeriods,
		"Months":     months,
		"CSVURL":     link("/admin/orders.csv", f.Status),
		"Payments":   orderPayments,
		"Deliveries": orderDeliveries,
		"Limited":    len(orders) == service.MaxOrderList,
	}})
}

func (h *Handler) orderDetail(w http.ResponseWriter, r *http.Request) {
	o, err := h.orders.GetByID(pathInt(r, "id"))
	if err != nil {
		if msg := userError(err); msg != "" {
			http.Error(w, msg, http.StatusNotFound)
			return
		}
		h.serverError(w, err)
		return
	}
	info, err := h.store.Info()
	if err != nil {
		h.serverError(w, err)
		return
	}
	h.render(w, r, "order", pageData{Title: fmt.Sprintf("Pesanan #%d", o.ID), Nav: "orders", Data: map[string]any{
		"Order": o,
		"Phone": o.CustomerPhone,
		"Chat":  orderChat(o, info.StoreSettings),
		"NoBankInfo": o.Status == domain.StatusPending && o.PaymentMethod == domain.PaymentTransfer &&
			info.BankInfo == "",
	}})
}

func (h *Handler) orderStatus(w http.ResponseWriter, r *http.Request) {
	id := pathInt(r, "id")
	var err error
	if status := r.PostFormValue("status"); status == domain.StatusCancelled {
		err = h.orders.Cancel(id, r.PostFormValue("reason"))
	} else {
		err = h.orders.UpdateStatus(id, status)
	}
	back(w, r, fmt.Sprintf("/admin/orders/%d", id), err, "status")
}

// ── Products ──────────────────────────────────────────────────────────────

func (h *Handler) productList(w http.ResponseWriter, r *http.Request) {
	showArchived := r.URL.Query().Get("arsip") == "1"
	all, err := h.products.List(true)
	if err != nil {
		h.serverError(w, err)
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	var list []domain.Product
	archived := 0
	for _, p := range all {
		if !p.Active {
			archived++
		}
		if p.Active == showArchived {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(p.Name), q) {
			continue
		}
		list = append(list, p)
	}
	h.render(w, r, "products", pageData{Title: "Produk", Nav: "products", Data: map[string]any{
		"Products": list, "ShowArchived": showArchived, "ArchivedCount": archived, "Q": q,
	}})
}

type productForm struct {
	Product   *domain.Product
	IsNew     bool
	Types     []domain.Option
	Cats      []domain.Category // visible ones, plus the product's own
	Brands    []domain.Brand    // visible ones, for suggestions
	BrandName string            // what goes in the brand box
	Badges    []domain.Option
	Presets   map[string]string
	MaxPhoto  int
}

func (h *Handler) renderProductForm(w http.ResponseWriter, r *http.Request, p *domain.Product, isNew bool, errMsg string) {
	title := "Edit Produk"
	if isNew {
		title = "Tambah Produk"
	}
	if len(p.Variants) == 0 {
		p.Variants = []domain.Variant{{}}
	}
	cats, err := h.catalog.Categories(true)
	if err != nil {
		h.serverError(w, err)
		return
	}
	visibleCats := cats[:0:0]
	for _, c := range cats {
		if c.Active || c.Slug == p.Category {
			visibleCats = append(visibleCats, c)
		}
	}
	brands, err := h.catalog.Brands(true)
	if err != nil {
		h.serverError(w, err)
		return
	}
	// p.Brand is a slug for saved products, or whatever was typed when the
	// form comes back with an error.
	brandName := p.Brand
	var visibleBrands []domain.Brand
	for _, b := range brands {
		if b.Slug == p.Brand {
			brandName = b.Name
		}
		if b.Active {
			visibleBrands = append(visibleBrands, b)
		}
	}
	if errMsg != "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}
	h.render(w, r, "product", pageData{Title: title, Nav: "products", Error: errMsg, Data: productForm{
		Product: p, IsNew: isNew,
		Types: domain.ProductTypes, Cats: visibleCats, Brands: visibleBrands, BrandName: brandName,
		Badges: domain.Badges,
		Presets: map[string]string{
			"Baju (S–XXL)": strings.Join(repository.SizesClothing, ","),
			"Anak":         strings.Join(repository.SizesChildren, ","),
			"Sarung":       strings.Join(repository.SizesSarong, ","),
			"Free Size":    strings.Join(repository.SizesFree, ","),
		},
		MaxPhoto: 10,
	}})
}

func (h *Handler) productNew(w http.ResponseWriter, r *http.Request) {
	h.renderProductForm(w, r, &domain.Product{Type: "fashion", Category: "wanita", Brand: "lainnya"}, true, "")
}

func (h *Handler) productEdit(w http.ResponseWriter, r *http.Request) {
	p, err := h.products.Get(pathInt(r, "id"))
	if err != nil {
		if msg := userError(err); msg != "" {
			http.Error(w, msg, http.StatusNotFound)
			return
		}
		h.serverError(w, err)
		return
	}
	h.renderProductForm(w, r, p, false, "")
}

// parseProductForm reads the product fields and variant rows.
func parseProductForm(r *http.Request) (*domain.Product, error) {
	price, err := strconv.Atoi(strings.ReplaceAll(strings.ReplaceAll(r.PostFormValue("price"), ".", ""), " ", ""))
	if err != nil {
		return nil, fmt.Errorf("harga harus berupa angka")
	}
	p := &domain.Product{
		Name:     r.PostFormValue("name"),
		Type:     r.PostFormValue("type"),
		Category: r.PostFormValue("category"),
		Brand:    r.PostFormValue("brand"),
		Badge:    r.PostFormValue("badge"),
		Desc:     r.PostFormValue("desc"),
		Price:    price,
	}
	ids, colors, sizes, stocks := r.PostForm["v_id"], r.PostForm["v_color"], r.PostForm["v_size"], r.PostForm["v_stock"]
	if len(colors) != len(ids) || len(sizes) != len(ids) || len(stocks) != len(ids) {
		return nil, fmt.Errorf("data varian tidak lengkap, muat ulang halaman")
	}
	for i := range ids {
		color, size := strings.TrimSpace(colors[i]), strings.TrimSpace(sizes[i])
		stockText := strings.TrimSpace(stocks[i])
		if color == "" && size == "" && (stockText == "" || stockText == "0") && ids[i] == "" && len(ids) > 1 {
			continue // empty spare row
		}
		stock, err := strconv.Atoi(stockText)
		if err != nil {
			return nil, fmt.Errorf("stok baris %d harus berupa angka", i+1)
		}
		id, _ := strconv.Atoi(ids[i])
		p.Variants = append(p.Variants, domain.Variant{ID: id, Color: color, Size: size, Stock: stock})
	}
	return p, nil
}

func (h *Handler) productSave(w http.ResponseWriter, r *http.Request) {
	id := pathInt(r, "id") // 0 for /admin/products/new
	isNew := id == 0

	var existing *domain.Product
	if !isNew {
		var err error
		if existing, err = h.products.Get(id); err != nil {
			back(w, r, "/admin/products", err, "")
			return
		}
	}

	p, perr := parseProductForm(r)
	if perr != nil {
		if p == nil {
			p = &domain.Product{}
		}
		p.ID = id
		h.renderProductForm(w, r, p, isNew, perr.Error())
		return
	}
	p.ID = id
	if existing != nil {
		p.Image, p.Thumb = existing.Image, existing.Thumb
		if p.Category == existing.Category {
			p.Emoji = existing.Emoji // otherwise Save takes the new category's
		}
	}

	// Process the photo first: a rejected one must leave the product unchanged.
	var full, thumb string
	if file, _, ferr := r.FormFile("photo"); ferr == nil {
		defer file.Close()
		var err error
		if full, thumb, err = h.images.Save(id, file); err != nil {
			msg := userError(err)
			if msg == "" {
				h.serverError(w, err)
				return
			}
			h.renderProductForm(w, r, p, isNew, msg)
			return
		}
	}

	savedID, err := h.products.Save(p)
	if err != nil {
		h.images.Delete(full, thumb)
		msg := userError(err)
		if msg == "" {
			h.serverError(w, err)
			return
		}
		h.renderProductForm(w, r, p, isNew, msg)
		return
	}

	switch {
	case full != "":
		if err := h.products.SetImage(savedID, full, thumb); err != nil {
			h.images.Delete(full, thumb)
			h.serverError(w, err)
			return
		}
		h.images.Delete(p.Image, p.Thumb)
	case r.PostFormValue("remove_photo") == "1" && p.Image != "":
		if err := h.products.SetImage(savedID, "", ""); err != nil {
			h.serverError(w, err)
			return
		}
		h.images.Delete(p.Image, p.Thumb)
	}

	okKey := "saved"
	if isNew {
		okKey = "created"
	}
	back(w, r, fmt.Sprintf("/admin/products/%d", savedID), nil, okKey)
}

func (h *Handler) productArchive(active bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := pathInt(r, "id")
		err := h.products.SetActive(id, active)
		key := "archived"
		if active {
			key = "restored"
		}
		back(w, r, fmt.Sprintf("/admin/products/%d", id), err, key)
	}
}

// ── Settings ──────────────────────────────────────────────────────────────

func (h *Handler) settingsPage(w http.ResponseWriter, r *http.Request) {
	info, err := h.store.Info()
	if err != nil {
		h.serverError(w, err)
		return
	}
	h.render(w, r, "settings", pageData{Title: "Pengaturan", Nav: "settings", Data: info})
}

func (h *Handler) settingsSave(w http.ResponseWriter, r *http.Request) {
	err := h.store.SaveSettings(&domain.StoreSettings{
		Name:     r.PostFormValue("name"),
		WANumber: r.PostFormValue("wa_number"),
		Address:  r.PostFormValue("address"),
		Hours:    r.PostFormValue("hours"),
		MapsURL:  r.PostFormValue("maps_url"),
		BankInfo: r.PostFormValue("bank_info"),
	})
	back(w, r, "/admin/settings", err, "saved")
}

func (h *Handler) zoneAdd(w http.ResponseWriter, r *http.Request) {
	fee, err := strconv.Atoi(strings.ReplaceAll(r.PostFormValue("fee"), ".", ""))
	if err != nil {
		back(w, r, "/admin/settings", domain.NewError(domain.ErrInvalidInput, "ongkir harus berupa angka"), "")
		return
	}
	back(w, r, "/admin/settings#zona", h.store.AddZone(r.PostFormValue("name"), fee), "zone")
}

func (h *Handler) zoneDelete(w http.ResponseWriter, r *http.Request) {
	back(w, r, "/admin/settings#zona", h.store.DeleteZone(pathInt(r, "id")), "zone")
}

// ordersDeleteAll clears the order history, e.g. after trying out the shop.
// A database backup is made first; without one nothing is deleted.
func (h *Handler) ordersDeleteAll(w http.ResponseWriter, r *http.Request) {
	const page = "/admin/settings#hapus-pesanan"
	if strings.ToUpper(strings.TrimSpace(r.PostFormValue("confirm"))) != "HAPUS" {
		back(w, r, page, domain.NewError(domain.ErrInvalidInput, "ketik HAPUS untuk menghapus semua pesanan"), "")
		return
	}
	if err := h.backup(); err != nil {
		back(w, r, page, fmt.Errorf("backup before deleting orders: %w", err), "")
		return
	}
	n, err := h.orders.DeleteAll(r.PostFormValue("return_stock") == "1")
	if err == nil {
		log.Printf("admin: %d pesanan dihapus", n)
	}
	back(w, r, page, err, "orders-deleted")
}

func (h *Handler) passwordChange(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r)
	if r.PostFormValue("new") != r.PostFormValue("confirm") {
		back(w, r, "/admin/settings", domain.NewError(domain.ErrInvalidInput, "konfirmasi password tidak sama"), "")
		return
	}
	err := h.auth.ChangePassword(sess.AdminID, r.PostFormValue("current"), r.PostFormValue("new"))
	if err != nil {
		back(w, r, "/admin/settings", err, "")
		return
	}
	// The current session was deleted too: log in again.
	http.Redirect(w, r, "/admin/login?next=/admin/settings", http.StatusSeeOther)
}

// ── Brand & kategori ────────────────────────────────────────────────────────

type catalogData struct {
	Brands []domain.Brand
	Groups []catalogGroup // categories per product type
	Colors []domain.Option
	Types  []domain.Option
	// Products per brand / category slug, archived ones included, so the page
	// can show what blocks a delete.
	ByBrand    map[string][]domain.Product
	ByCategory map[string][]domain.Product
}

type catalogGroup struct {
	Label string
	Cats  []domain.Category
}

func (h *Handler) catalogPage(w http.ResponseWriter, r *http.Request) {
	brands, err := h.catalog.Brands(true)
	if err != nil {
		h.serverError(w, err)
		return
	}
	cats, err := h.catalog.Categories(true)
	if err != nil {
		h.serverError(w, err)
		return
	}
	products, err := h.products.List(true)
	if err != nil {
		h.serverError(w, err)
		return
	}
	d := catalogData{Brands: brands, Colors: domain.BrandColors, Types: domain.ProductTypes,
		ByBrand: map[string][]domain.Product{}, ByCategory: map[string][]domain.Product{}}
	for _, p := range products {
		d.ByBrand[p.Brand] = append(d.ByBrand[p.Brand], p)
		d.ByCategory[p.Category] = append(d.ByCategory[p.Category], p)
	}
	for _, t := range domain.ProductTypes {
		g := catalogGroup{Label: t.Label}
		for _, c := range cats {
			if c.Type == t.Value {
				g.Cats = append(g.Cats, c)
			}
		}
		d.Groups = append(d.Groups, g)
	}
	h.render(w, r, "catalog", pageData{Title: "Brand & Kategori", Nav: "products", Data: d})
}

func (h *Handler) brandAdd(w http.ResponseWriter, r *http.Request) {
	_, err := h.catalog.AddBrand(r.PostFormValue("name"))
	back(w, r, "/admin/catalog#brand", err, "brand")
}

func (h *Handler) brandUpdate(w http.ResponseWriter, r *http.Request) {
	err := h.catalog.UpdateBrand(pathInt(r, "id"), r.PostFormValue("name"),
		r.PostFormValue("color"), r.PostFormValue("active") == "1")
	back(w, r, "/admin/catalog#brand", err, "brand")
}

func (h *Handler) brandDelete(w http.ResponseWriter, r *http.Request) {
	back(w, r, "/admin/catalog#brand", h.catalog.DeleteBrand(pathInt(r, "id"), r.PostFormValue("move_to")), "brand-deleted")
}

func (h *Handler) categoryAdd(w http.ResponseWriter, r *http.Request) {
	_, err := h.catalog.AddCategory(r.PostFormValue("name"), r.PostFormValue("emoji"), r.PostFormValue("type"))
	back(w, r, "/admin/catalog#kategori", err, "category")
}

func (h *Handler) categoryUpdate(w http.ResponseWriter, r *http.Request) {
	err := h.catalog.UpdateCategory(pathInt(r, "id"), r.PostFormValue("name"),
		r.PostFormValue("emoji"), r.PostFormValue("active") == "1")
	back(w, r, "/admin/catalog#kategori", err, "category")
}

func (h *Handler) categoryDelete(w http.ResponseWriter, r *http.Request) {
	back(w, r, "/admin/catalog#kategori", h.catalog.DeleteCategory(pathInt(r, "id")), "category")
}
