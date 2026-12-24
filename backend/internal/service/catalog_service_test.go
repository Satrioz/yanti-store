package service

import (
	"errors"
	"testing"

	"github.com/Satrioz/yanti-store/internal/domain"
)

func findBrand(t *testing.T, f fixture, slug string) domain.Brand {
	t.Helper()
	brands, err := f.catalog.Brands(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range brands {
		if b.Slug == slug {
			return b
		}
	}
	t.Fatalf("brand %q not found", slug)
	return domain.Brand{}
}

func TestResolveBrand_ExistingByNameOrSlug(t *testing.T) {
	f := newFixture(t)
	for _, in := range []string{"Wardah", "  wardah ", "WARDAH"} {
		got, err := f.catalog.ResolveBrand(in)
		if err != nil || got != "wardah" {
			t.Errorf("ResolveBrand(%q) = %q, %v", in, got, err)
		}
	}
	before, _ := f.catalog.Brands(true)
	if got, _ := f.catalog.ResolveBrand("lainnya"); got != "lainnya" {
		t.Errorf("slug lookup = %q", got)
	}
	after, _ := f.catalog.Brands(true)
	if len(after) != len(before) {
		t.Error("resolving an existing brand created a new one")
	}
}

func TestResolveBrand_CreatesNew(t *testing.T) {
	f := newFixture(t)
	slug, err := f.catalog.ResolveBrand("  Zoya   Cosmetics! ")
	if err != nil {
		t.Fatal(err)
	}
	if slug != "zoya-cosmetics" {
		t.Fatalf("slug = %q", slug)
	}
	b := findBrand(t, f, slug)
	if b.Name != "Zoya Cosmetics!" || !b.Active || !domain.ValidOption(domain.BrandColors, b.Color) {
		t.Errorf("brand = %+v", b)
	}
	// The palette is spread: the new brand doesn't reuse a seeded color.
	for _, seeded := range []string{"rabbani", "nibras", "wardah", "lainnya"} {
		if findBrand(t, f, seeded).Color == b.Color {
			t.Errorf("new brand reuses %s's color %s", seeded, b.Color)
		}
	}
	// Typing it again in another case resolves to the same brand.
	if again, _ := f.catalog.ResolveBrand("zoya cosmetics"); again != slug {
		t.Errorf("second resolve = %q", again)
	}
}

func TestResolveBrand_ReactivatesHidden(t *testing.T) {
	f := newFixture(t)
	b := findBrand(t, f, "nibras")
	if err := f.catalog.UpdateBrand(b.ID, b.Name, b.Color, false); err != nil {
		t.Fatal(err)
	}
	visible, _ := f.catalog.Brands(false)
	for _, v := range visible {
		if v.Slug == "nibras" {
			t.Fatal("hidden brand still listed")
		}
	}
	if got, err := f.catalog.ResolveBrand("Nibras"); err != nil || got != "nibras" {
		t.Fatalf("resolve hidden = %q, %v", got, err)
	}
	if !findBrand(t, f, "nibras").Active {
		t.Error("hidden brand not shown again after being typed")
	}
}

func TestBrandSlugs_UniqueAndNotReserved(t *testing.T) {
	f := newFixture(t)
	promo, err := f.catalog.AddBrand("Promo")
	if err != nil {
		t.Fatal(err)
	}
	if promo.Slug == "promo" {
		t.Error("reserved slug promo used")
	}
	a, _ := f.catalog.AddBrand("Ab")
	b, err := f.catalog.AddBrand("A-b")
	if err != nil {
		t.Fatal(err)
	}
	if a.Slug == b.Slug {
		t.Errorf("duplicate slug %q", a.Slug)
	}
	if _, err := f.catalog.AddBrand("???"); err != nil {
		t.Errorf("symbol-only name: %v", err)
	}
}

func TestBrandValidation(t *testing.T) {
	f := newFixture(t)
	if _, err := f.catalog.AddBrand(" "); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("empty: %v", err)
	}
	if _, err := f.catalog.AddBrand("rabbani"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("duplicate add: %v", err)
	}
	w := findBrand(t, f, "wardah")
	if err := f.catalog.UpdateBrand(w.ID, "Rabbani", w.Color, true); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("rename to existing: %v", err)
	}
	if err := f.catalog.UpdateBrand(w.ID, "Wardah", "#ff0000", true); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("color outside palette: %v", err)
	}
	if err := f.catalog.UpdateBrand(w.ID, "Wardah Beauty", "#1e40af", true); err != nil {
		t.Fatal(err)
	}
	if got := findBrand(t, f, "wardah"); got.Name != "Wardah Beauty" || got.Color != "#1e40af" {
		t.Errorf("updated = %+v", got)
	}
}

func TestDeleteBrand(t *testing.T) {
	f := newFixture(t)
	if err := f.catalog.DeleteBrand(findBrand(t, f, "lainnya").ID, "rabbani"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("delete lainnya: %v", err)
	}
	if r := findBrand(t, f, "rabbani"); r.Products == 0 {
		t.Fatal("seed: rabbani has no products")
	} else if err := f.catalog.DeleteBrand(r.ID, ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("delete brand in use: %v", err)
	}
	nb, _ := f.catalog.AddBrand("Kosong")
	if err := f.catalog.DeleteBrand(nb.ID, ""); err != nil {
		t.Fatal(err)
	}
	if err := f.catalog.DeleteBrand(nb.ID, ""); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("delete twice: %v", err)
	}
}

func TestDeleteBrand_MovesProducts(t *testing.T) {
	f := newFixture(t)
	r, other := findBrand(t, f, "rabbani"), findBrand(t, f, "lainnya")
	for _, bad := range []string{"rabbani", "tidak-ada"} {
		if err := f.catalog.DeleteBrand(r.ID, bad); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("move to %q: %v", bad, err)
		}
	}
	if got := findBrand(t, f, "rabbani").Products; got != r.Products {
		t.Fatalf("failed delete changed products: %d, want %d", got, r.Products)
	}
	if err := f.catalog.DeleteBrand(r.ID, "lainnya"); err != nil {
		t.Fatal(err)
	}
	if got := findBrand(t, f, "lainnya").Products; got != other.Products+r.Products {
		t.Errorf("lainnya has %d products, want %d", got, other.Products+r.Products)
	}
	brands, _ := f.catalog.Brands(true)
	for _, b := range brands {
		if b.Slug == "rabbani" {
			t.Error("brand not deleted")
		}
	}
}

func TestProductSave_NewBrandTyped(t *testing.T) {
	f := newFixture(t)
	p := validProduct()
	p.Brand = "Ria Miranda"
	id, err := f.products.Save(p)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := f.products.Get(id)
	if got.Brand != "ria-miranda" {
		t.Errorf("brand = %q", got.Brand)
	}
	if findBrand(t, f, "ria-miranda").Products != 1 {
		t.Error("product count not 1")
	}
}

func TestCategories(t *testing.T) {
	f := newFixture(t)
	c, err := f.catalog.AddCategory("Lip Tint", "💋", "beauty")
	if err != nil {
		t.Fatal(err)
	}
	if c.Slug != "lip-tint" || c.Type != "beauty" {
		t.Fatalf("added = %+v", c)
	}
	cats, _ := f.catalog.Categories(true)
	if last := cats[len(cats)-1]; last.Slug != "lip-tint" {
		t.Errorf("new category not last in its type: %+v", last)
	}
	if _, err := f.catalog.AddCategory("lip tint", "", "beauty"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("duplicate: %v", err)
	}
	if _, err := f.catalog.AddCategory("Lip Tint", "", "fashion"); err != nil {
		t.Errorf("same name in another type should be allowed: %v", err)
	}
	if _, err := f.catalog.AddCategory("Mobil", "", "otomotif"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("bad type: %v", err)
	}
	if _, err := f.catalog.AddCategory("Semua", "", "beauty"); err != nil {
		t.Fatal(err)
	} else if cat, _ := f.catalog.Category("semua"); cat != nil {
		t.Error("reserved slug semua used")
	}

	// A product can use the new category, and then it can't be deleted.
	p := validProduct()
	p.Type, p.Category = "beauty", "lip-tint"
	if _, err := f.products.Save(p); err != nil {
		t.Fatal(err)
	}
	cat, _ := f.catalog.Category("lip-tint")
	if err := f.catalog.DeleteCategory(cat.ID); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("delete in use: %v", err)
	}
	if err := f.catalog.UpdateCategory(cat.ID, "Lip Tint & Gloss", "💋", false); err != nil {
		t.Fatal(err)
	}
	visible, _ := f.catalog.Categories(false)
	for _, v := range visible {
		if v.Slug == "lip-tint" {
			t.Error("hidden category still listed")
		}
	}
}

func TestStoreInfoListsCatalog(t *testing.T) {
	f := newFixture(t)
	info, err := f.store.Info()
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Brands) < 4 || len(info.Categories) < 6 {
		t.Errorf("brands=%d categories=%d", len(info.Brands), len(info.Categories))
	}
}
