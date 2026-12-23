package repository

import (
	"database/sql"
	"fmt"

	"github.com/Satrioz/yanti-store/internal/domain"
)

// StoreRepository holds the store profile (settings) and shipping zones.
type StoreRepository interface {
	Settings() (*domain.StoreSettings, error)
	SaveSettings(s *domain.StoreSettings) error
	Zones() ([]domain.ShippingZone, error)
	FindZone(id int) (*domain.ShippingZone, error)
	AddZone(name string, fee int) error
	DeleteZone(id int) error
}

type sqlStoreRepo struct{ db *sql.DB }

// NewStoreRepository returns a SQLite-backed StoreRepository.
func NewStoreRepository(db *sql.DB) StoreRepository { return &sqlStoreRepo{db: db} }

// settingKeys maps setting keys to struct fields.
func settingKeys(s *domain.StoreSettings) map[string]*string {
	return map[string]*string{
		"name":      &s.Name,
		"wa_number": &s.WANumber,
		"address":   &s.Address,
		"hours":     &s.Hours,
		"maps_url":  &s.MapsURL,
		"bank_info": &s.BankInfo,
	}
}

func (r *sqlStoreRepo) Settings() (*domain.StoreSettings, error) {
	s := &domain.StoreSettings{}
	fields := settingKeys(s)
	rows, err := r.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, fmt.Errorf("query settings: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		if f, ok := fields[k]; ok {
			*f = v
		}
	}
	return s, rows.Err()
}

func (r *sqlStoreRepo) SaveSettings(s *domain.StoreSettings) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for k, v := range settingKeys(s) {
		if _, err := tx.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
			ON CONFLICT (key) DO UPDATE SET value = excluded.value`, k, *v); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *sqlStoreRepo) Zones() ([]domain.ShippingZone, error) {
	rows, err := r.db.Query(`SELECT id, name, fee FROM shipping_zones ORDER BY fee, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	zones := []domain.ShippingZone{}
	for rows.Next() {
		var z domain.ShippingZone
		if err := rows.Scan(&z.ID, &z.Name, &z.Fee); err != nil {
			return nil, err
		}
		zones = append(zones, z)
	}
	return zones, rows.Err()
}

func (r *sqlStoreRepo) FindZone(id int) (*domain.ShippingZone, error) {
	var z domain.ShippingZone
	err := r.db.QueryRow(`SELECT id, name, fee FROM shipping_zones WHERE id = ?`, id).Scan(&z.ID, &z.Name, &z.Fee)
	if err == sql.ErrNoRows {
		return nil, domain.NewError(domain.ErrInvalidInput, "zona pengiriman tidak ditemukan")
	}
	return &z, err
}

func (r *sqlStoreRepo) AddZone(name string, fee int) error {
	_, err := r.db.Exec(`INSERT INTO shipping_zones (name, fee) VALUES (?, ?)`, name, fee)
	return err
}

func (r *sqlStoreRepo) DeleteZone(id int) error {
	_, err := r.db.Exec(`DELETE FROM shipping_zones WHERE id = ?`, id)
	return err
}
