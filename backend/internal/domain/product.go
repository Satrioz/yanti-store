package domain

import "time"

// WIB is the store's local time zone (Lampung, UTC+7, no DST).
var WIB = time.FixedZone("WIB", 7*60*60)

// Product represents a single item in the store.
type Product struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Category string    `json:"category"` // wanita | pria | anak | makeup | skincare | perawatan
	Brand    string    `json:"brand"`    // rabbani | nibras | wardah | lainnya
	Type     string    `json:"type"`     // fashion | beauty
	Price    int       `json:"price"`
	Emoji    string    `json:"emoji"`
	Badge    string    `json:"badge"` // Terlaris | Baru | Promo | ""
	Desc     string    `json:"desc"`
	Image    string    `json:"image"` // URL path of the full image, "" when none
	Thumb    string    `json:"thumb"` // URL path of the thumbnail, "" when none
	Active   bool      `json:"-"`     // archived products are hidden from the shop
	Variants []Variant `json:"variants"`
	// Stock is the sum of all variant stock (computed, not stored).
	Stock int `json:"stock"`
}

// Variant is one sellable colour/size combination of a product.
// Color and Size may be empty (e.g. a lipstick with a single size).
type Variant struct {
	ID        int    `json:"id"`
	ProductID int    `json:"product_id"`
	Color     string `json:"color"`
	Size      string `json:"size"`
	Stock     int    `json:"stock"`
}

// Label is "Color · Size" without empty parts.
func (v Variant) Label() string {
	switch {
	case v.Color != "" && v.Size != "":
		return v.Color + " · " + v.Size
	case v.Color != "":
		return v.Color
	default:
		return v.Size
	}
}

// SumStock fills p.Stock from its variants.
func (p *Product) SumStock() {
	p.Stock = 0
	for _, v := range p.Variants {
		p.Stock += v.Stock
	}
}

// Product types, categories and brands accepted by the admin form.
var (
	ProductTypes = []Option{{"fashion", "Fashion"}, {"beauty", "Kosmetik"}}
	Categories   = []Option{
		{"wanita", "Wanita"}, {"pria", "Pria"}, {"anak", "Anak-anak"},
		{"makeup", "Makeup"}, {"skincare", "Skincare"}, {"perawatan", "Perawatan"},
	}
	Brands = []Option{{"rabbani", "Rabbani"}, {"nibras", "Nibras"}, {"wardah", "Wardah"}, {"lainnya", "Lainnya"}}
	Badges = []Option{{"", "Tanpa label"}, {"Terlaris", "Terlaris"}, {"Baru", "Baru"}, {"Promo", "Promo"}}
)

// Option is a value/label pair for select boxes.
type Option struct {
	Value string
	Label string
}

// ValidOption reports whether value is one of opts.
func ValidOption(opts []Option, value string) bool {
	for _, o := range opts {
		if o.Value == value {
			return true
		}
	}
	return false
}
