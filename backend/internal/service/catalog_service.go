package service

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
)

const (
	maxBrandNameLen    = 40
	maxCategoryNameLen = 30
)

// CatalogService manages brands and categories.
type CatalogService interface {
	// Brands / Categories: hidden ones are included only when asked (admin).
	Brands(includeHidden bool) ([]domain.Brand, error)
	Categories(includeHidden bool) ([]domain.Category, error)

	// ResolveBrand turns what the admin typed in the product form into a brand
	// slug: an existing brand (matched case-insensitively, by name or slug) or
	// a newly created one. A hidden brand that is typed again is shown again.
	ResolveBrand(input string) (string, error)
	// Category returns the category with this slug, or an error.
	Category(slug string) (*domain.Category, error)

	AddBrand(name string) (*domain.Brand, error)
	UpdateBrand(id int, name, color string, active bool) error
	// DeleteBrand deletes a brand. When products still use it, moveTo must be
	// the slug of the brand they move to; otherwise it may be empty.
	DeleteBrand(id int, moveTo string) error

	AddCategory(name, emoji, typ string) (*domain.Category, error)
	UpdateCategory(id int, name, emoji string, active bool) error
	DeleteCategory(id int) error
}

type catalogService struct{ repo repository.CatalogRepository }

// NewCatalogService creates a CatalogService.
func NewCatalogService(repo repository.CatalogRepository) CatalogService {
	return &catalogService{repo: repo}
}

func (s *catalogService) Brands(includeHidden bool) ([]domain.Brand, error) {
	return s.repo.Brands(includeHidden)
}

func (s *catalogService) Categories(includeHidden bool) ([]domain.Category, error) {
	return s.repo.Categories(includeHidden)
}

// cleanName trims and collapses inner whitespace; key is its lowercase form.
func cleanName(s string) (name, key string) {
	name = strings.Join(strings.Fields(s), " ")
	return name, strings.ToLower(name)
}

// slugify makes a URL-safe id: "Zoya Cosmetics!" → "zoya-cosmetics".
func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			dash = false
		case b.Len() > 0 && !dash:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// uniqueSlug returns slugify(name), or with -2, -3… appended if taken.
func (s *catalogService) uniqueSlug(table, name, fallback string) (string, error) {
	base := slugify(name)
	if base == "" {
		base = fallback
	}
	slug := base
	for i := 2; ; i++ {
		taken := domain.ReservedSlugs[slug]
		if !taken {
			var err error
			if taken, err = s.repo.SlugTaken(table, slug); err != nil {
				return "", err
			}
		}
		if !taken {
			return slug, nil
		}
		slug = base + "-" + strconv.Itoa(i)
	}
}

func validBrandName(name string) error {
	switch {
	case name == "":
		return invalid("nama brand wajib diisi")
	case utf8.RuneCountInString(name) > maxBrandNameLen:
		return invalid("nama brand maksimal %d karakter", maxBrandNameLen)
	}
	return nil
}

// nextColor spreads new brands over the palette.
func (s *catalogService) nextColor() (string, error) {
	brands, err := s.repo.Brands(true)
	if err != nil {
		return "", err
	}
	used := map[string]int{}
	for _, b := range brands {
		used[b.Color]++
	}
	best := domain.BrandColors[0].Value
	for _, c := range domain.BrandColors {
		if used[c.Value] < used[best] {
			best = c.Value
		}
	}
	return best, nil
}

func (s *catalogService) ResolveBrand(input string) (string, error) {
	name, key := cleanName(input)
	if err := validBrandName(name); err != nil {
		return "", err
	}
	b, err := s.repo.FindBrandByKey(key)
	if err != nil {
		return "", err
	}
	if b == nil {
		// The form may also send a slug (e.g. "lainnya"), or a near-duplicate
		// such as "Zoya Cosmetics" for "Zoya Cosmetics!": same slug, same brand.
		if slug := slugify(name); slug != "" {
			if b, err = s.repo.FindBrandBySlug(slug); err != nil {
				return "", err
			}
		}
	}
	if b != nil {
		if !b.Active {
			b.Active = true
			_, bkey := cleanName(b.Name)
			if err := s.repo.UpdateBrand(b, bkey); err != nil {
				return "", err
			}
		}
		return b.Slug, nil
	}
	nb, err := s.AddBrand(name)
	if err != nil {
		return "", err
	}
	return nb.Slug, nil
}

func (s *catalogService) AddBrand(input string) (*domain.Brand, error) {
	name, key := cleanName(input)
	if err := validBrandName(name); err != nil {
		return nil, err
	}
	if b, err := s.repo.FindBrandByKey(key); err != nil {
		return nil, err
	} else if b != nil {
		return nil, invalid("brand %q sudah ada", b.Name)
	}
	slug, err := s.uniqueSlug("brands", name, "brand")
	if err != nil {
		return nil, err
	}
	color, err := s.nextColor()
	if err != nil {
		return nil, err
	}
	b := &domain.Brand{Slug: slug, Name: name, Color: color, Active: true}
	if err := s.repo.CreateBrand(b, key); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *catalogService) UpdateBrand(id int, input, color string, active bool) error {
	b, err := s.repo.FindBrand(id)
	if err != nil {
		return err
	}
	name, key := cleanName(input)
	if err := validBrandName(name); err != nil {
		return err
	}
	if !domain.ValidOption(domain.BrandColors, color) {
		return invalid("pilih warna dari daftar")
	}
	if other, err := s.repo.FindBrandByKey(key); err != nil {
		return err
	} else if other != nil && other.ID != id {
		return invalid("brand %q sudah ada", other.Name)
	}
	b.Name, b.Color, b.Active = name, color, active
	return s.repo.UpdateBrand(b, key)
}

func (s *catalogService) DeleteBrand(id int, moveTo string) error {
	b, err := s.repo.FindBrand(id)
	if err != nil {
		return err
	}
	if b.Slug == "lainnya" {
		return invalid("brand Lainnya dipakai untuk produk tanpa brand, tidak bisa dihapus")
	}
	if b.Products == 0 {
		return s.repo.DeleteBrand(b, "")
	}
	if moveTo == "" {
		return invalid("brand %s masih dipakai %d produk: pilih brand tujuan untuk produknya", b.Name, b.Products)
	}
	target, err := s.repo.FindBrandBySlug(moveTo)
	if err != nil {
		return err
	}
	if target == nil || target.ID == b.ID {
		return invalid("brand tujuan tidak valid, pilih brand lain dari daftar")
	}
	return s.repo.DeleteBrand(b, target.Slug)
}

func (s *catalogService) Category(slug string) (*domain.Category, error) {
	c, err := s.repo.FindCategoryBySlug(slug)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, invalid("kategori tidak dikenal")
	}
	return c, nil
}

func validCategory(name, emoji string) error {
	switch {
	case name == "":
		return invalid("nama kategori wajib diisi")
	case utf8.RuneCountInString(name) > maxCategoryNameLen:
		return invalid("nama kategori maksimal %d karakter", maxCategoryNameLen)
	case utf8.RuneCountInString(emoji) > 8:
		return invalid("emoji maksimal 1 emoji")
	}
	return nil
}

func (s *catalogService) AddCategory(input, emoji, typ string) (*domain.Category, error) {
	name, key := cleanName(input)
	emoji = strings.TrimSpace(emoji)
	if err := validCategory(name, emoji); err != nil {
		return nil, err
	}
	if !domain.ValidOption(domain.ProductTypes, typ) {
		return nil, invalid("jenis kategori tidak dikenal")
	}
	if c, err := s.repo.FindCategoryByKey(typ, key); err != nil {
		return nil, err
	} else if c != nil {
		return nil, invalid("kategori %q sudah ada", c.Name)
	}
	slug, err := s.uniqueSlug("categories", name, "kategori")
	if err != nil {
		return nil, err
	}
	c := &domain.Category{Slug: slug, Name: name, Emoji: emoji, Type: typ, Active: true}
	if err := s.repo.CreateCategory(c, key); err != nil {
		return nil, err
	}
	return c, nil
}

// UpdateCategory changes name, emoji and visibility. The type is fixed: its
// products would otherwise end up in the wrong shop tab.
func (s *catalogService) UpdateCategory(id int, input, emoji string, active bool) error {
	c, err := s.repo.FindCategory(id)
	if err != nil {
		return err
	}
	name, key := cleanName(input)
	emoji = strings.TrimSpace(emoji)
	if err := validCategory(name, emoji); err != nil {
		return err
	}
	if other, err := s.repo.FindCategoryByKey(c.Type, key); err != nil {
		return err
	} else if other != nil && other.ID != id {
		return invalid("kategori %q sudah ada", other.Name)
	}
	c.Name, c.Emoji, c.Active = name, emoji, active
	return s.repo.UpdateCategory(c, key)
}

func (s *catalogService) DeleteCategory(id int) error {
	c, err := s.repo.FindCategory(id)
	if err != nil {
		return err
	}
	if c.Products > 0 {
		return invalid("kategori %s masih dipakai %d produk: pindahkan produknya dulu, atau sembunyikan kategori ini", c.Name, c.Products)
	}
	return s.repo.DeleteCategory(id)
}
