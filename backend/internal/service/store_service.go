package service

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
)

// StoreInfo is what the shop needs to know about the store.
type StoreInfo struct {
	domain.StoreSettings
	Zones      []domain.ShippingZone `json:"zones"`
	Brands     []domain.Brand        `json:"brands"`     // visible brands
	Categories []domain.Category     `json:"categories"` // visible categories
}

// StoreService manages the store profile and shipping zones.
type StoreService interface {
	Info() (*StoreInfo, error)
	SaveSettings(s *domain.StoreSettings) error
	AddZone(name string, fee int) error
	DeleteZone(id int) error
}

type storeService struct {
	repo    repository.StoreRepository
	catalog CatalogService
}

// NewStoreService creates a StoreService.
func NewStoreService(repo repository.StoreRepository, catalog CatalogService) StoreService {
	return &storeService{repo: repo, catalog: catalog}
}

func (s *storeService) Info() (*StoreInfo, error) {
	settings, err := s.repo.Settings()
	if err != nil {
		return nil, err
	}
	zones, err := s.repo.Zones()
	if err != nil {
		return nil, err
	}
	brands, err := s.catalog.Brands(false)
	if err != nil {
		return nil, err
	}
	cats, err := s.catalog.Categories(false)
	if err != nil {
		return nil, err
	}
	return &StoreInfo{StoreSettings: *settings, Zones: zones, Brands: brands, Categories: cats}, nil
}

// NormalizeWA turns 08xx / +62 8xx / 62-8xx into 628xx.
func NormalizeWA(n string) string {
	var b strings.Builder
	for _, r := range n {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	if strings.HasPrefix(d, "0") {
		d = "62" + d[1:]
	}
	return d
}

func (s *storeService) SaveSettings(st *domain.StoreSettings) error {
	st.Name = strings.TrimSpace(st.Name)
	st.WANumber = NormalizeWA(st.WANumber)
	st.Address = strings.TrimSpace(st.Address)
	st.Hours = strings.TrimSpace(st.Hours)
	st.MapsURL = strings.TrimSpace(st.MapsURL)
	st.BankInfo = strings.TrimSpace(st.BankInfo)

	switch {
	case st.Name == "":
		return invalid("nama toko wajib diisi")
	case !strings.HasPrefix(st.WANumber, "62") || len(st.WANumber) < 10 || len(st.WANumber) > 15:
		return invalid("nomor WhatsApp tidak valid (contoh: 081234567890)")
	case utf8.RuneCountInString(st.Address) > 300 || utf8.RuneCountInString(st.Hours) > 100 ||
		utf8.RuneCountInString(st.BankInfo) > 500 || utf8.RuneCountInString(st.Name) > 60:
		return invalid("isian terlalu panjang")
	}
	if st.MapsURL != "" {
		u, err := url.Parse(st.MapsURL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return invalid("link Google Maps harus diawali https://")
		}
	}
	return s.repo.SaveSettings(st)
}

func (s *storeService) AddZone(name string, fee int) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 60 {
		return invalid("nama zona wajib diisi (maks. 60 karakter)")
	}
	if fee < 0 || fee > 1_000_000 {
		return invalid("ongkir tidak valid")
	}
	return s.repo.AddZone(name, fee)
}

func (s *storeService) DeleteZone(id int) error { return s.repo.DeleteZone(id) }
