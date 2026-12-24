package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Satrioz/yanti-store/internal/domain"
)

// CatalogRepository stores brands and categories.
type CatalogRepository interface {
	Brands(includeHidden bool) ([]domain.Brand, error)
	FindBrand(id int) (*domain.Brand, error)
	FindBrandBySlug(slug string) (*domain.Brand, error)
	FindBrandByKey(nameKey string) (*domain.Brand, error)
	CreateBrand(b *domain.Brand, nameKey string) error
	UpdateBrand(b *domain.Brand, nameKey string) error
	// DeleteBrand removes a brand. Products still using it get the brand slug
	// moveTo in the same transaction.
	DeleteBrand(b *domain.Brand, moveTo string) error

	Categories(includeHidden bool) ([]domain.Category, error)
	FindCategory(id int) (*domain.Category, error)
	FindCategoryBySlug(slug string) (*domain.Category, error)
	FindCategoryByKey(typ, nameKey string) (*domain.Category, error)
	CreateCategory(c *domain.Category, nameKey string) error
	// UpdateCategory also gives a changed emoji to the products that took theirs
	// from this category; products with an emoji of their own keep it.
	UpdateCategory(c *domain.Category, nameKey string) error
	DeleteCategory(id int) error

	SlugTaken(table, slug string) (bool, error)
}

type sqlCatalogRepo struct{ db *sql.DB }

// NewCatalogRepository returns a SQLite-backed CatalogRepository.
func NewCatalogRepository(db *sql.DB) CatalogRepository { return &sqlCatalogRepo{db: db} }

// Brands are listed by name, with "Lainnya" (no brand) always last.
const brandSelect = `SELECT b.id, b.slug, b.name, b.color, b.active,
	(SELECT COUNT(*) FROM products p WHERE p.brand = b.slug)
	FROM brands b`

func scanBrand(row interface{ Scan(...any) error }) (*domain.Brand, error) {
	var b domain.Brand
	var active int
	if err := row.Scan(&b.ID, &b.Slug, &b.Name, &b.Color, &active, &b.Products); err != nil {
		return nil, err
	}
	b.Active = active == 1
	return &b, nil
}

func (r *sqlCatalogRepo) Brands(includeHidden bool) ([]domain.Brand, error) {
	q := brandSelect
	if !includeHidden {
		q += ` WHERE b.active = 1`
	}
	q += ` ORDER BY b.slug = 'lainnya', b.name COLLATE NOCASE`
	rows, err := r.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query brands: %w", err)
	}
	defer rows.Close()
	var out []domain.Brand
	for rows.Next() {
		b, err := scanBrand(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

func (r *sqlCatalogRepo) findBrand(where string, arg any) (*domain.Brand, error) {
	b, err := scanBrand(r.db.QueryRow(brandSelect+` WHERE `+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return b, err
}

func (r *sqlCatalogRepo) FindBrand(id int) (*domain.Brand, error) {
	b, err := r.findBrand(`b.id = ?`, id)
	if err == nil && b == nil {
		return nil, domain.NewError(domain.ErrNotFound, "brand tidak ditemukan")
	}
	return b, err
}

// FindBrandBySlug / FindBrandByKey return nil, nil when there is no match.
func (r *sqlCatalogRepo) FindBrandBySlug(slug string) (*domain.Brand, error) {
	return r.findBrand(`b.slug = ?`, slug)
}

func (r *sqlCatalogRepo) FindBrandByKey(nameKey string) (*domain.Brand, error) {
	return r.findBrand(`b.name_key = ?`, nameKey)
}

func (r *sqlCatalogRepo) CreateBrand(b *domain.Brand, nameKey string) error {
	res, err := r.db.Exec(`INSERT INTO brands (slug, name, name_key, color, active, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, b.Slug, b.Name, nameKey, b.Color, boolInt(b.Active), time.Now().Unix())
	if err != nil {
		return fmt.Errorf("insert brand: %w", err)
	}
	id, _ := res.LastInsertId()
	b.ID = int(id)
	return nil
}

func (r *sqlCatalogRepo) UpdateBrand(b *domain.Brand, nameKey string) error {
	_, err := r.db.Exec(`UPDATE brands SET name = ?, name_key = ?, color = ?, active = ? WHERE id = ?`,
		b.Name, nameKey, b.Color, boolInt(b.Active), b.ID)
	if err != nil {
		return fmt.Errorf("update brand: %w", err)
	}
	return nil
}

func (r *sqlCatalogRepo) DeleteBrand(b *domain.Brand, moveTo string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if moveTo != "" {
		if _, err := tx.Exec(`UPDATE products SET brand = ?, updated_at = ? WHERE brand = ?`,
			moveTo, time.Now().Unix(), b.Slug); err != nil {
			return fmt.Errorf("move brand products: %w", err)
		}
	}
	if _, err := tx.Exec(`DELETE FROM brands WHERE id = ?`, b.ID); err != nil {
		return fmt.Errorf("delete brand: %w", err)
	}
	return tx.Commit()
}

// Categories are listed per type in their sort order.
const categorySelect = `SELECT c.id, c.slug, c.name, c.emoji, c.type, c.sort_order, c.active,
	(SELECT COUNT(*) FROM products p WHERE p.category = c.slug)
	FROM categories c`

func scanCategory(row interface{ Scan(...any) error }) (*domain.Category, error) {
	var c domain.Category
	var active int
	if err := row.Scan(&c.ID, &c.Slug, &c.Name, &c.Emoji, &c.Type, &c.SortOrder, &active, &c.Products); err != nil {
		return nil, err
	}
	c.Active = active == 1
	return &c, nil
}

func (r *sqlCatalogRepo) Categories(includeHidden bool) ([]domain.Category, error) {
	q := categorySelect
	if !includeHidden {
		q += ` WHERE c.active = 1`
	}
	q += ` ORDER BY c.type = 'beauty', c.sort_order, c.id`
	rows, err := r.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()
	var out []domain.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *sqlCatalogRepo) findCategory(where string, args ...any) (*domain.Category, error) {
	c, err := scanCategory(r.db.QueryRow(categorySelect+` WHERE `+where, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func (r *sqlCatalogRepo) FindCategory(id int) (*domain.Category, error) {
	c, err := r.findCategory(`c.id = ?`, id)
	if err == nil && c == nil {
		return nil, domain.NewError(domain.ErrNotFound, "kategori tidak ditemukan")
	}
	return c, err
}

// FindCategoryBySlug / FindCategoryByKey return nil, nil when there is no match.
func (r *sqlCatalogRepo) FindCategoryBySlug(slug string) (*domain.Category, error) {
	return r.findCategory(`c.slug = ?`, slug)
}

func (r *sqlCatalogRepo) FindCategoryByKey(typ, nameKey string) (*domain.Category, error) {
	return r.findCategory(`c.type = ? AND c.name_key = ?`, typ, nameKey)
}

func (r *sqlCatalogRepo) CreateCategory(c *domain.Category, nameKey string) error {
	// New categories go after the existing ones of the same type.
	res, err := r.db.Exec(`INSERT INTO categories (slug, name, name_key, emoji, type, sort_order, active, created_at)
		VALUES (?, ?, ?, ?, ?, (SELECT COALESCE(MAX(sort_order), 0) + 10 FROM categories WHERE type = ?), ?, ?)`,
		c.Slug, c.Name, nameKey, c.Emoji, c.Type, c.Type, boolInt(c.Active), time.Now().Unix())
	if err != nil {
		return fmt.Errorf("insert category: %w", err)
	}
	id, _ := res.LastInsertId()
	c.ID = int(id)
	return nil
}

func (r *sqlCatalogRepo) UpdateCategory(c *domain.Category, nameKey string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE products SET emoji = COALESCE(NULLIF(?, ''), ?)
		WHERE category = ? AND emoji = (SELECT COALESCE(NULLIF(emoji, ''), ?) FROM categories WHERE id = ?)`,
		c.Emoji, domain.DefaultEmoji, c.Slug, domain.DefaultEmoji, c.ID); err != nil {
		return fmt.Errorf("update product emoji: %w", err)
	}
	if _, err := tx.Exec(`UPDATE categories SET name = ?, name_key = ?, emoji = ?, active = ? WHERE id = ?`,
		c.Name, nameKey, c.Emoji, boolInt(c.Active), c.ID); err != nil {
		return fmt.Errorf("update category: %w", err)
	}
	return tx.Commit()
}

func (r *sqlCatalogRepo) DeleteCategory(id int) error {
	_, err := r.db.Exec(`DELETE FROM categories WHERE id = ?`, id)
	return err
}

// SlugTaken reports whether slug is already used in table (brands/categories).
func (r *sqlCatalogRepo) SlugTaken(table, slug string) (bool, error) {
	if table != "brands" && table != "categories" {
		return false, fmt.Errorf("unknown table %q", table)
	}
	var n int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE slug = ?`, slug).Scan(&n)
	return n > 0, err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
