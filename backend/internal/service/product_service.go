package service

import (
	"strings"
	"unicode/utf8"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
)

const (
	maxProductNameLen = 120
	maxProductDescLen = 2000
	maxVariantLen     = 40
	maxVariants       = 100
	maxPrice          = 100_000_000
	maxVariantStock   = 100_000
)

// ProductService defines the business logic contract for products.
type ProductService interface {
	// GetAll / GetByID serve the shop: archived products are hidden.
	GetAll() ([]domain.Product, error)
	GetByID(id int) (*domain.Product, error)

	// Admin.
	List(includeArchived bool) ([]domain.Product, error)
	Get(id int) (*domain.Product, error)
	Save(p *domain.Product) (int, error)
	SetActive(id int, active bool) error
	SetImage(id int, image, thumb string) error
}

type productService struct {
	repo repository.ProductRepository
}

// NewProductService creates a ProductService wired to the given repository.
func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) GetAll() ([]domain.Product, error) {
	return s.repo.FindAll(false)
}

func (s *productService) GetByID(id int) (*domain.Product, error) {
	p, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if !p.Active {
		return nil, domain.NewError(domain.ErrNotFound, "produk %d tidak ditemukan", id)
	}
	return p, nil
}

func (s *productService) List(includeArchived bool) ([]domain.Product, error) {
	return s.repo.FindAll(includeArchived)
}

func (s *productService) Get(id int) (*domain.Product, error) {
	if id <= 0 {
		return nil, invalid("id produk tidak valid")
	}
	return s.repo.FindByID(id)
}

// Save validates and stores a product from the admin form.
func (s *productService) Save(p *domain.Product) (int, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Desc = strings.TrimSpace(p.Desc)
	p.Emoji = strings.TrimSpace(p.Emoji)

	switch {
	case p.Name == "":
		return 0, invalid("nama produk wajib diisi")
	case utf8.RuneCountInString(p.Name) > maxProductNameLen:
		return 0, invalid("nama produk maksimal %d karakter", maxProductNameLen)
	case utf8.RuneCountInString(p.Desc) > maxProductDescLen:
		return 0, invalid("deskripsi maksimal %d karakter", maxProductDescLen)
	case utf8.RuneCountInString(p.Emoji) > 8:
		return 0, invalid("emoji maksimal 1 emoji")
	case !domain.ValidOption(domain.ProductTypes, p.Type):
		return 0, invalid("jenis produk tidak dikenal")
	case !domain.ValidOption(domain.Categories, p.Category):
		return 0, invalid("kategori tidak dikenal")
	case !domain.ValidOption(domain.Brands, p.Brand):
		return 0, invalid("brand tidak dikenal")
	case !domain.ValidOption(domain.Badges, p.Badge):
		return 0, invalid("label tidak dikenal")
	case p.Price <= 0 || p.Price > maxPrice:
		return 0, invalid("harga harus lebih dari 0")
	case len(p.Variants) == 0:
		return 0, invalid("minimal 1 varian (boleh tanpa warna/ukuran)")
	case len(p.Variants) > maxVariants:
		return 0, invalid("maksimal %d varian", maxVariants)
	}
	if p.Emoji == "" {
		p.Emoji = "🛍️"
	}

	seen := map[string]bool{}
	for i := range p.Variants {
		v := &p.Variants[i]
		v.Color = strings.TrimSpace(v.Color)
		v.Size = strings.TrimSpace(v.Size)
		if utf8.RuneCountInString(v.Color) > maxVariantLen || utf8.RuneCountInString(v.Size) > maxVariantLen {
			return 0, invalid("warna/ukuran maksimal %d karakter", maxVariantLen)
		}
		if v.Stock < 0 || v.Stock > maxVariantStock {
			return 0, invalid("stok harus 0–%d", maxVariantStock)
		}
		key := strings.ToLower(v.Color) + "|" + strings.ToLower(v.Size)
		if seen[key] {
			label := v.Label()
			if label == "" {
				label = "tanpa warna/ukuran"
			}
			return 0, invalid("varian %q tercantum dua kali", label)
		}
		seen[key] = true
	}
	return s.repo.Save(p)
}

func (s *productService) SetActive(id int, active bool) error { return s.repo.SetActive(id, active) }

func (s *productService) SetImage(id int, image, thumb string) error {
	return s.repo.SetImage(id, image, thumb)
}
