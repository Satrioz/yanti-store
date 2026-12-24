package service

import (
	"errors"
	"testing"

	"github.com/Satrioz/yanti-store/internal/domain"
)

func validProduct() *domain.Product {
	return &domain.Product{
		Name: "Gamis Baru", Type: "fashion", Category: "wanita", Brand: "lainnya", Price: 150000,
		Variants: []domain.Variant{{Color: "Hitam", Size: "M", Stock: 3}, {Color: "Hitam", Size: "L", Stock: 2}},
	}
}

func TestProductSave_CreateEditVariants(t *testing.T) {
	f := newFixture(t)
	id, err := f.products.Save(validProduct())
	if err != nil {
		t.Fatal(err)
	}
	p, _ := f.products.Get(id)
	if p.Stock != 5 || len(p.Variants) != 2 || p.Emoji != "🧕" { // emoji of the category
		t.Fatalf("created = %+v", p)
	}

	// Edit: change one variant's stock, drop the other, add a new one.
	keep := p.Variants[0]
	keep.Stock = 10
	p.Variants = []domain.Variant{keep, {Color: "Navy", Size: "M", Stock: 1}}
	if _, err := f.products.Save(p); err != nil {
		t.Fatal(err)
	}
	p2, _ := f.products.Get(id)
	if p2.Stock != 11 || len(p2.Variants) != 2 || p2.Variants[0].ID != keep.ID {
		t.Errorf("edited = %+v", p2.Variants)
	}
}

func TestProductSave_Validation(t *testing.T) {
	cases := map[string]func(*domain.Product){
		"no name":                func(p *domain.Product) { p.Name = " " },
		"zero price":             func(p *domain.Product) { p.Price = 0 },
		"bad category":           func(p *domain.Product) { p.Category = "mobil" },
		"no brand":               func(p *domain.Product) { p.Brand = "  " },
		"category of other type": func(p *domain.Product) { p.Category = "makeup" },
		"no variants":            func(p *domain.Product) { p.Variants = nil },
		"negative stock":         func(p *domain.Product) { p.Variants[0].Stock = -1 },
		"duplicate variant":      func(p *domain.Product) { p.Variants[1].Size = " m " },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			p := validProduct()
			mutate(p)
			if _, err := f.products.Save(p); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestArchivedHiddenFromShop(t *testing.T) {
	f := newFixture(t)
	if err := f.products.SetActive(3, false); err != nil {
		t.Fatal(err)
	}
	all, _ := f.products.GetAll()
	for _, p := range all {
		if p.ID == 3 {
			t.Fatal("archived product listed in shop")
		}
	}
	if _, err := f.products.GetByID(3); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetByID archived: err = %v", err)
	}
	if _, err := f.products.Get(3); err != nil {
		t.Errorf("admin Get archived: %v", err)
	}
}

func TestStoreSettingsNormalizeWA(t *testing.T) {
	f := newFixture(t)
	s := &domain.StoreSettings{Name: "Toko", WANumber: "0812-3456-7890"}
	if err := f.store.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	info, _ := f.store.Info()
	if info.WANumber != "6281234567890" {
		t.Errorf("WA = %q", info.WANumber)
	}
	bad := &domain.StoreSettings{Name: "Toko", WANumber: "123"}
	if err := f.store.SaveSettings(bad); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("short WA: err = %v", err)
	}
	evil := &domain.StoreSettings{Name: "Toko", WANumber: "081234567890", MapsURL: "javascript:alert(1)"}
	if err := f.store.SaveSettings(evil); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("javascript: maps URL accepted: err = %v", err)
	}
}

func TestCategoryEmojiReachesProducts(t *testing.T) {
	f := newFixture(t)
	id, err := f.products.Save(validProduct())
	if err != nil {
		t.Fatal(err)
	}
	own := validProduct()
	own.Name, own.Emoji = "Punya sendiri", "🎀"
	ownID, err := f.products.Save(own)
	if err != nil {
		t.Fatal(err)
	}
	cat, _ := f.catalog.Category("wanita")
	for _, step := range []struct{ set, want string }{{"🌸", "🌸"}, {"", domain.DefaultEmoji}, {"🧕", "🧕"}} {
		if err := f.catalog.UpdateCategory(cat.ID, cat.Name, step.set, true); err != nil {
			t.Fatal(err)
		}
		if p, _ := f.products.Get(id); p.Emoji != step.want {
			t.Errorf("after %q: emoji = %q, want %q", step.set, p.Emoji, step.want)
		}
		if p, _ := f.products.Get(ownID); p.Emoji != "🎀" {
			t.Errorf("own emoji changed to %q", p.Emoji)
		}
	}
}
