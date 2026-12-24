package admin

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Satrioz/yanti-store/internal/domain"
)

// orderCSV downloads the orders of the current filter, for Excel or Sheets.
func (h *Handler) orderCSV(w http.ResponseWriter, r *http.Request) {
	f, period := orderFilter(r)
	orders, err := h.orders.Export(f)
	if err != nil {
		h.serverError(w, err)
		return
	}
	name := "pesanan"
	if period != "" {
		name += "-" + map[string]string{"hari": "hari-ini", "7": "7-hari", "30": "30-hari"}[period]
		if isMonth(period) {
			name = "pesanan-" + period
		}
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.csv"`)
	writeOrderCSV(w, orders)
}

// writeOrderCSV writes one row per order. Excel with Indonesian settings
// expects ";" between columns, and the BOM makes it read UTF-8.
func writeOrderCSV(w io.Writer, orders []domain.Order) error {
	io.WriteString(w, "\ufeff")
	c := csv.NewWriter(w)
	c.Comma, c.UseCRLF = ';', true
	c.Write([]string{"No. Pesanan", "Tanggal", "Jam", "Nama", "WhatsApp", "Produk", "Jumlah Barang",
		"Subtotal", "Ongkir", "Total", "Omzet", "Pembayaran", "Pengiriman", "Zona", "Alamat", "Lokasi", "Catatan", "Status", "Alasan Batal"})
	for _, o := range orders {
		var items []string
		qty := 0
		for _, it := range o.Items {
			s := it.Name
			if v := (domain.Variant{Color: it.Color, Size: it.Size}).Label(); v != "" {
				s += " (" + v + ")"
			}
			items = append(items, fmt.Sprintf("%s x%d", s, it.Qty))
			qty += it.Qty
		}
		revenue := 0 // same rule as the dashboard
		if domain.CountsAsRevenue(o.Status) {
			revenue = o.Total
		}
		at := o.CreatedAt.In(domain.WIB)
		c.Write([]string{
			strconv.Itoa(o.ID), at.Format("2006-01-02"), at.Format("15:04"),
			csvText(o.CustomerName), csvPhone(o.CustomerPhone), csvText(strings.Join(items, ", ")), strconv.Itoa(qty),
			strconv.Itoa(o.Subtotal), strconv.Itoa(o.ShippingFee), strconv.Itoa(o.Total), strconv.Itoa(revenue),
			domain.PaymentLabel(o.PaymentMethod), domain.DeliveryLabel(o.DeliveryMethod), csvText(o.ZoneName),
			csvText(o.Address), o.MapsURL(), csvText(o.Note), domain.StatusLabel(o.Status), csvText(o.CancelReason),
		})
	}
	c.Flush()
	return c.Error()
}

// csvText stops spreadsheets from running customer input as a formula.
func csvText(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// csvPhone adds dashes, so spreadsheets keep the leading zero.
func csvPhone(p string) string {
	if len(p) <= 8 {
		return p[:len(p)/2] + "-" + p[len(p)/2:]
	}
	return p[:4] + "-" + p[4:8] + "-" + p[8:]
}
