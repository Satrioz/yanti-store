package domain

import "time"

// DefaultEmoji is shown for products without a photo whose category has no emoji.
const DefaultEmoji = "🛍️"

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

// Product types and badges accepted by the admin form. Brands and categories
// live in the database (see Brand, Category) and are managed in the admin.
var (
	ProductTypes = []Option{{"fashion", "Fashion"}, {"beauty", "Kosmetik"}}
	Badges       = []Option{{"", "Tanpa label"}, {"Terlaris", "Terlaris"}, {"Baru", "Baru"}, {"Promo", "Promo"}}
)

// Brand is a product brand. Slug is what products store and never changes;
// Name can be edited. Hidden brands keep their products but disappear from
// the shop filters and the admin suggestions.
type Brand struct {
	ID       int    `json:"-"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	Active   bool   `json:"-"`
	Products int    `json:"-"` // number of products (any status) using it
}

// Category belongs to one product type (fashion or beauty).
type Category struct {
	ID        int    `json:"-"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Emoji     string `json:"emoji"`
	Type      string `json:"type"`
	SortOrder int    `json:"-"`
	Active    bool   `json:"-"`
	Products  int    `json:"-"`
}

// BrandColors are the label colours an admin can pick. Each has at least
// 4.5:1 contrast both as text on white and behind white text.
var BrandColors = []Option{
	{"#1a5276", "Biru"}, {"#1e40af", "Biru tua"}, {"#0e7490", "Toska"},
	{"#1a7a4a", "Hijau"}, {"#4d7c0f", "Zaitun"}, {"#6c3483", "Ungu"},
	{"#a21caf", "Fuchsia"}, {"#be123c", "Merah"}, {"#9a3412", "Bata"},
	{"#854d0e", "Cokelat"}, {"#7a5c7e", "Mauve"}, {"#334155", "Abu tua"},
}

// ReservedSlugs are used by the shop's own filters ("all", the promo pseudo
// category) and can't be taken by a brand or category.
var ReservedSlugs = map[string]bool{"semua": true, "promo": true}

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
