package repository

import (
	"database/sql"
	"fmt"

	"github.com/Satrioz/yanti-store/internal/domain"
)

// Size and colour presets, also offered as shortcuts in the admin form.
var (
	SizesClothing = []string{"S", "M", "L", "XL", "XXL"}
	SizesChildren = []string{"2-3 Th", "4-5 Th", "6-7 Th", "8-9 Th", "10-11 Th"}
	SizesSarong   = []string{"120x220", "130x230"}
	SizesFree     = []string{"Free Size"}
)

var (
	seedFashionColors = [][]string{
		{"Hitam", "Navy", "Dusty Pink"},
		{"Putih", "Abu-abu", "Hijau Sage"},
		{"Maroon", "Coklat", "Cream"},
	}
	seedBeautyShades = [][]string{
		{"Natural", "Nude", "Rose"},
		{"Coral", "Red", "Berry"},
	}
)

// Seed fills an empty database with the starter catalogue, store settings
// and shipping zones. It does nothing if products already exist.
func Seed(db *sql.DB) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM products`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	products := NewProductRepository(db)
	for i, p := range seedProductList() {
		p.ID = 0
		p.Variants = seedVariants(p, i)
		if _, err := products.Save(&p); err != nil {
			return fmt.Errorf("seed product %q: %w", p.Name, err)
		}
	}

	store := NewStoreRepository(db)
	if err := store.SaveSettings(&domain.StoreSettings{
		Name:     "Yanti Store",
		WANumber: domain.PlaceholderWA,
		Address:  "Desa Sidorejo, Lampung Timur",
		Hours:    "Setiap hari 08.00–20.00 WIB",
		BankInfo: "",
	}); err != nil {
		return err
	}
	for _, z := range []domain.ShippingZone{
		{Name: "Desa Sidorejo", Fee: 0},
		{Name: "Desa tetangga (±5 km)", Fee: 10000},
		{Name: "Satu kecamatan", Fee: 15000},
	} {
		if err := store.AddZone(z.Name, z.Fee); err != nil {
			return err
		}
	}
	return nil
}

// seedVariants builds colour×size variants and spreads p.Stock over them.
func seedVariants(p domain.Product, i int) []domain.Variant {
	var colors, sizes []string
	switch {
	case p.Type == "beauty":
		if p.Category == "makeup" {
			colors = seedBeautyShades[i%len(seedBeautyShades)]
		} else {
			colors = []string{""}
		}
		sizes = []string{""}
	case p.Emoji == "🧦": // sarung
		colors, sizes = seedFashionColors[i%3][:2], SizesSarong
	case p.Emoji == "🧣" || p.Emoji == "🎩": // hijab, peci
		colors, sizes = seedFashionColors[i%3], SizesFree
	case p.Category == "anak":
		colors, sizes = seedFashionColors[i%3][:2], SizesChildren
	default:
		colors, sizes = seedFashionColors[i%3][:2], SizesClothing
	}

	var vs []domain.Variant
	for _, c := range colors {
		for _, s := range sizes {
			vs = append(vs, domain.Variant{Color: c, Size: s})
		}
	}
	for k := 0; k < p.Stock; k++ {
		vs[k%len(vs)].Stock++
	}
	return vs
}
