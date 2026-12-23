package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Satrioz/yanti-store/internal/domain"
)

// ProductRepository defines the contract for product data access.
type ProductRepository interface {
	// FindAll returns products with their variants. includeArchived=false
	// returns only products visible in the shop.
	FindAll(includeArchived bool) ([]domain.Product, error)
	FindByID(id int) (*domain.Product, error)
	// Save inserts (ID == 0) or updates a product and replaces its variants:
	// variants with an ID are updated, without an ID inserted, and existing
	// ones missing from p.Variants deleted. Returns the product ID.
	Save(p *domain.Product) (int, error)
	SetActive(id int, active bool) error
	SetImage(id int, image, thumb string) error
}

type sqlProductRepo struct{ db *sql.DB }

// NewProductRepository returns a SQLite-backed ProductRepository.
func NewProductRepository(db *sql.DB) ProductRepository {
	return &sqlProductRepo{db: db}
}

const productCols = `id, name, type, category, brand, price, emoji, badge, description, image, thumb, active`

func scanProduct(row interface{ Scan(...any) error }) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.Name, &p.Type, &p.Category, &p.Brand, &p.Price,
		&p.Emoji, &p.Badge, &p.Desc, &p.Image, &p.Thumb, &p.Active)
	return p, err
}

func (r *sqlProductRepo) FindAll(includeArchived bool) ([]domain.Product, error) {
	q := `SELECT ` + productCols + ` FROM products`
	if !includeArchived {
		q += ` WHERE active = 1`
	}
	q += ` ORDER BY id`

	rows, err := r.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	var products []domain.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		products = append(products, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Rows are closed before the next query: the pool has one connection.
	byProduct, err := r.variantsByProduct("")
	if err != nil {
		return nil, err
	}
	for i := range products {
		products[i].Variants = byProduct[products[i].ID]
		if products[i].Variants == nil {
			products[i].Variants = []domain.Variant{}
		}
		products[i].SumStock()
	}
	return products, nil
}

func (r *sqlProductRepo) FindByID(id int) (*domain.Product, error) {
	p, err := scanProduct(r.db.QueryRow(`SELECT `+productCols+` FROM products WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return nil, domain.NewError(domain.ErrNotFound, "produk %d tidak ditemukan", id)
	}
	if err != nil {
		return nil, fmt.Errorf("query product %d: %w", id, err)
	}
	byProduct, err := r.variantsByProduct(fmt.Sprintf("WHERE product_id = %d", id))
	if err != nil {
		return nil, err
	}
	p.Variants = byProduct[id]
	if p.Variants == nil {
		p.Variants = []domain.Variant{}
	}
	p.SumStock()
	return &p, nil
}

// variantsByProduct loads variants grouped by product. where must be a
// trusted, code-built clause.
func (r *sqlProductRepo) variantsByProduct(where string) (map[int][]domain.Variant, error) {
	rows, err := r.db.Query(`SELECT id, product_id, color, size, stock FROM product_variants ` +
		where + ` ORDER BY product_id, sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("query variants: %w", err)
	}
	defer rows.Close()
	out := make(map[int][]domain.Variant)
	for rows.Next() {
		var v domain.Variant
		if err := rows.Scan(&v.ID, &v.ProductID, &v.Color, &v.Size, &v.Stock); err != nil {
			return nil, err
		}
		out[v.ProductID] = append(out[v.ProductID], v)
	}
	return out, rows.Err()
}

func (r *sqlProductRepo) Save(p *domain.Product) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	now := time.Now().Unix()
	id := p.ID
	if id == 0 {
		res, err := tx.Exec(`INSERT INTO products
			(name, type, category, brand, price, emoji, badge, description, image, thumb, active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
			p.Name, p.Type, p.Category, p.Brand, p.Price, p.Emoji, p.Badge, p.Desc, p.Image, p.Thumb, now, now)
		if err != nil {
			return 0, fmt.Errorf("insert product: %w", err)
		}
		last, _ := res.LastInsertId()
		id = int(last)
	} else {
		res, err := tx.Exec(`UPDATE products SET name = ?, type = ?, category = ?, brand = ?, price = ?,
			emoji = ?, badge = ?, description = ?, updated_at = ? WHERE id = ?`,
			p.Name, p.Type, p.Category, p.Brand, p.Price, p.Emoji, p.Badge, p.Desc, now, id)
		if err != nil {
			return 0, fmt.Errorf("update product: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return 0, domain.NewError(domain.ErrNotFound, "produk %d tidak ditemukan", id)
		}
	}

	// Replace variants.
	keep := []string{}
	for i, v := range p.Variants {
		if v.ID != 0 {
			res, err := tx.Exec(`UPDATE product_variants SET color = ?, size = ?, stock = ?, sort_order = ?
				WHERE id = ? AND product_id = ?`, v.Color, v.Size, v.Stock, i, v.ID, id)
			if err != nil {
				return 0, variantErr(err)
			}
			if n, _ := res.RowsAffected(); n == 1 {
				keep = append(keep, fmt.Sprint(v.ID))
				continue
			}
			// Unknown ID (e.g. stale form): insert it as new below.
		}
		res, err := tx.Exec(`INSERT INTO product_variants (product_id, color, size, stock, sort_order)
			VALUES (?, ?, ?, ?, ?)`, id, v.Color, v.Size, v.Stock, i)
		if err != nil {
			return 0, variantErr(err)
		}
		last, _ := res.LastInsertId()
		keep = append(keep, fmt.Sprint(last))
	}
	del := `DELETE FROM product_variants WHERE product_id = ?`
	if len(keep) > 0 {
		del += ` AND id NOT IN (` + strings.Join(keep, ",") + `)` // ints only
	}
	if _, err := tx.Exec(del, id); err != nil {
		return 0, fmt.Errorf("delete variants: %w", err)
	}
	return id, tx.Commit()
}

func variantErr(err error) error {
	if strings.Contains(err.Error(), "UNIQUE") {
		return domain.NewError(domain.ErrInvalidInput, "ada varian warna/ukuran yang sama dua kali")
	}
	return fmt.Errorf("save variant: %w", err)
}

func (r *sqlProductRepo) SetActive(id int, active bool) error {
	res, err := r.db.Exec(`UPDATE products SET active = ?, updated_at = ? WHERE id = ?`,
		active, time.Now().Unix(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.NewError(domain.ErrNotFound, "produk %d tidak ditemukan", id)
	}
	return nil
}

func (r *sqlProductRepo) SetImage(id int, image, thumb string) error {
	_, err := r.db.Exec(`UPDATE products SET image = ?, thumb = ?, updated_at = ? WHERE id = ?`,
		image, thumb, time.Now().Unix(), id)
	return err
}
