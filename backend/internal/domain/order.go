package domain

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Order statuses.
const (
	StatusPending   = "menunggu"     // dibuat pelanggan, stok sudah ditahan
	StatusConfirmed = "dikonfirmasi" // pemilik sudah konfirmasi lewat WA
	StatusShipped   = "dikirim"      // barang sudah dikirim / siap diambil
	StatusDone      = "selesai"
	StatusCancelled = "batal" // stok dikembalikan
)

// OrderStatuses lists every status in display order.
var OrderStatuses = []Option{
	{StatusPending, "Menunggu"},
	{StatusConfirmed, "Dikonfirmasi"},
	{StatusShipped, "Dikirim"},
	{StatusDone, "Selesai"},
	{StatusCancelled, "Batal"},
}

// nextStatuses is the allowed status transition table.
var nextStatuses = map[string][]string{
	StatusPending:   {StatusConfirmed, StatusCancelled},
	StatusConfirmed: {StatusShipped, StatusCancelled},
	StatusShipped:   {StatusDone},
}

// RevenueStatuses are the statuses whose orders count as sales.
var RevenueStatuses = []string{StatusConfirmed, StatusShipped, StatusDone}

// CountsAsRevenue reports whether orders in this status count as sales.
func CountsAsRevenue(status string) bool { return slices.Contains(RevenueStatuses, status) }

// CanTransition reports whether an order may move from one status to another.
func CanTransition(from, to string) bool {
	for _, s := range nextStatuses[from] {
		if s == to {
			return true
		}
	}
	return false
}

// NextStatuses returns the statuses an order in status s may move to.
func NextStatuses(s string) []string { return nextStatuses[s] }

// StatusLabel returns the human label of a status.
func StatusLabel(s string) string {
	for _, o := range OrderStatuses {
		if o.Value == s {
			return o.Label
		}
	}
	return s
}

// Delivery and payment methods.
const (
	DeliveryPickup  = "ambil" // ambil sendiri di toko
	DeliveryLocal   = "antar" // diantar ke zona sekitar, ongkir tetap
	DeliveryOutside = "luar"  // luar daerah, ongkir dikonfirmasi via WA

	PaymentCOD      = "cod"
	PaymentTransfer = "transfer"
)

// DeliveryLabel / PaymentLabel return human labels.
func DeliveryLabel(m string) string {
	switch m {
	case DeliveryPickup:
		return "Ambil di toko"
	case DeliveryLocal:
		return "Diantar"
	case DeliveryOutside:
		return "Luar daerah (ongkir via WA)"
	}
	return m
}

func PaymentLabel(m string) string {
	switch m {
	case PaymentCOD:
		return "Bayar di tempat (COD)"
	case PaymentTransfer:
		return "Transfer / QRIS"
	}
	return m
}

// LocationViaWA means the customer will share their location in the chat.
const LocationViaWA = "wa"

var coordPattern = regexp.MustCompile(`^-?\d{1,3}(\.\d{1,8})?,-?\d{1,3}(\.\d{1,8})?$`)

// ValidLocation reports whether s is an accepted Order.Location value.
func ValidLocation(s string) bool {
	if s == "" || s == LocationViaWA {
		return true
	}
	if !coordPattern.MatchString(s) {
		return false
	}
	latText, lngText, _ := strings.Cut(s, ",")
	lat, _ := strconv.ParseFloat(latText, 64)
	lng, _ := strconv.ParseFloat(lngText, 64)
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

// MapsURL links to the customer's location, or is "" without coordinates.
func (o Order) MapsURL() string {
	if o.Location == "" || o.Location == LocationViaWA {
		return ""
	}
	return "https://www.google.com/maps?q=" + o.Location
}

// Order represents a customer order.
type Order struct {
	ID             int         `json:"id"`
	Items          []OrderItem `json:"items"`
	Subtotal       int         `json:"subtotal"`
	ShippingFee    int         `json:"shipping_fee"`
	Total          int         `json:"total"`
	CustomerName   string      `json:"customer_name"`
	CustomerPhone  string      `json:"customer_phone"`
	Address        string      `json:"address"`
	Note           string      `json:"note"`
	DeliveryMethod string      `json:"delivery_method"`
	ZoneName       string      `json:"zone_name"`
	Location       string      `json:"location"` // "", LocationViaWA, or "lat,lng"
	PaymentMethod  string      `json:"payment_method"`
	Status         string      `json:"status"`
	CancelReason   string      `json:"-"` // why it was cancelled; admin only
	ClientKey      string      `json:"-"` // random, from the browser: the same key is the same order sent again
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

// OrderItem is one line inside an Order. Name, price and variant are copied
// at order time so later product edits don't change past orders.
type OrderItem struct {
	ProductID int    `json:"product_id"`
	VariantID int    `json:"variant_id"`
	Name      string `json:"name"`
	Emoji     string `json:"emoji"`
	Price     int    `json:"price"`
	Color     string `json:"color"`
	Size      string `json:"size"`
	Qty       int    `json:"qty"`
	Subtotal  int    `json:"subtotal"`
}

// OrderFilter narrows the admin order list. Zero values mean "any".
type OrderFilter struct {
	Status   string
	Query    string    // customer name, WhatsApp number, order number, or product name
	Since    time.Time // inclusive
	Until    time.Time // exclusive
	Payment  string
	Delivery string
}

// ShippingZone is a nearby delivery area with a fixed fee.
type ShippingZone struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Fee  int    `json:"fee"`
}

// StoreSettings is the editable store profile shown to customers.
type StoreSettings struct {
	Name     string `json:"name"`
	WANumber string `json:"wa_number"` // 62xxxxxxxxxx
	Address  string `json:"address"`
	Hours    string `json:"hours"`
	MapsURL  string `json:"maps_url"`
	BankInfo string `json:"bank_info"` // shown for transfer payments
}

// PlaceholderWA is the sample number shipped with the app.
const PlaceholderWA = "6281234567890"

// Stats is the admin dashboard summary.
type Stats struct {
	MonthRevenue  int // pesanan selesai/dikirim/dikonfirmasi bulan ini
	MonthOrders   int
	CountByStatus map[string]int
	TopProducts   []TopProduct
	LowStock      []LowStockVariant
	Monthly       []MonthRevenue
}

type TopProduct struct {
	ProductID int
	Name      string
	Qty       int
	Revenue   int
}

type LowStockVariant struct {
	ProductID int
	Name      string
	Variant   string
	Stock     int
}

type MonthRevenue struct {
	Month   string // "2026-12"
	Revenue int
	Orders  int
}
