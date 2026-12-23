package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Satrioz/yanti-store/internal/domain"
)

// OrderRepository defines the contract for order data access.
type OrderRepository interface {
	// Create stores the order and reserves stock for every item in one
	// transaction. If any variant lacks stock, nothing is stored and an
	// error wrapping domain.ErrInsufficientStock is returned.
	// Items must not repeat a variant (merge them first).
	Create(o *domain.Order) (*domain.Order, error)
	FindByID(id int) (*domain.Order, error)
	// List returns orders newest first; status "" means all statuses.
	List(status string, limit int) ([]domain.Order, error)
	// UpdateStatus moves an order to a new status, returning reserved stock
	// when it is cancelled. Invalid transitions return ErrInvalidInput.
	UpdateStatus(id int, to string) error
	// CancelExpired cancels pending orders created before cutoff and
	// returns how many were cancelled.
	CancelExpired(cutoff time.Time) (int, error)
	Stats(now time.Time) (*domain.Stats, error)
}

type sqlOrderRepo struct{ db *sql.DB }

// NewOrderRepository returns a SQLite-backed OrderRepository.
func NewOrderRepository(db *sql.DB) OrderRepository {
	return &sqlOrderRepo{db: db}
}

func (r *sqlOrderRepo) Create(o *domain.Order) (*domain.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	for _, it := range o.Items {
		res, err := tx.Exec(`UPDATE product_variants SET stock = stock - ?
			WHERE id = ? AND product_id = ? AND stock >= ?`, it.Qty, it.VariantID, it.ProductID, it.Qty)
		if err != nil {
			return nil, fmt.Errorf("reserve stock: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			var left int
			if err := tx.QueryRow(`SELECT stock FROM product_variants WHERE id = ? AND product_id = ?`,
				it.VariantID, it.ProductID).Scan(&left); err == sql.ErrNoRows {
				return nil, domain.NewError(domain.ErrInvalidInput, "varian %s tidak ditemukan", it.Name)
			}
			label := domain.Variant{Color: it.Color, Size: it.Size}.Label()
			if label != "" {
				label = " (" + label + ")"
			}
			return nil, domain.NewError(domain.ErrInsufficientStock,
				"stok %s%s tidak cukup (sisa %d, diminta %d)", it.Name, label, left, it.Qty)
		}
	}

	now := time.Now()
	o.Status = domain.StatusPending
	o.CreatedAt, o.UpdatedAt = now, now
	res, err := tx.Exec(`INSERT INTO orders (customer_name, customer_phone, address, note,
		delivery_method, zone_name, payment_method, subtotal, shipping_fee, total, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		o.CustomerName, o.CustomerPhone, o.Address, o.Note, o.DeliveryMethod, o.ZoneName,
		o.PaymentMethod, o.Subtotal, o.ShippingFee, o.Total, o.Status, now.Unix(), now.Unix())
	if err != nil {
		return nil, fmt.Errorf("insert order: %w", err)
	}
	id, _ := res.LastInsertId()
	o.ID = int(id)

	for _, it := range o.Items {
		if _, err := tx.Exec(`INSERT INTO order_items (order_id, product_id, variant_id, name, emoji,
			price, color, size, qty, subtotal) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			o.ID, it.ProductID, it.VariantID, it.Name, it.Emoji, it.Price, it.Color, it.Size, it.Qty, it.Subtotal); err != nil {
			return nil, fmt.Errorf("insert order item: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return o, nil
}

const orderCols = `id, customer_name, customer_phone, address, note, delivery_method, zone_name,
	payment_method, subtotal, shipping_fee, total, status, created_at, updated_at`

func scanOrder(row interface{ Scan(...any) error }) (domain.Order, error) {
	var o domain.Order
	var created, updated int64
	err := row.Scan(&o.ID, &o.CustomerName, &o.CustomerPhone, &o.Address, &o.Note, &o.DeliveryMethod,
		&o.ZoneName, &o.PaymentMethod, &o.Subtotal, &o.ShippingFee, &o.Total, &o.Status, &created, &updated)
	o.CreatedAt = time.Unix(created, 0).In(domain.WIB)
	o.UpdatedAt = time.Unix(updated, 0).In(domain.WIB)
	return o, err
}

func (r *sqlOrderRepo) FindByID(id int) (*domain.Order, error) {
	o, err := scanOrder(r.db.QueryRow(`SELECT `+orderCols+` FROM orders WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return nil, domain.NewError(domain.ErrNotFound, "pesanan %d tidak ditemukan", id)
	}
	if err != nil {
		return nil, err
	}
	items, err := r.itemsFor([]int{o.ID})
	if err != nil {
		return nil, err
	}
	o.Items = items[o.ID]
	return &o, nil
}

func (r *sqlOrderRepo) List(status string, limit int) ([]domain.Order, error) {
	q := `SELECT ` + orderCols + ` FROM orders`
	args := []any{}
	if status != "" {
		q += ` WHERE status = ?`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC, id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	var orders []domain.Order
	var ids []int
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
		ids = append(ids, o.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items, err := r.itemsFor(ids)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		orders[i].Items = items[orders[i].ID]
	}
	return orders, nil
}

func (r *sqlOrderRepo) itemsFor(ids []int) (map[int][]domain.OrderItem, error) {
	out := make(map[int][]domain.OrderItem)
	if len(ids) == 0 {
		return out, nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := r.db.Query(`SELECT order_id, COALESCE(product_id, 0), COALESCE(variant_id, 0), name, emoji,
		price, color, size, qty, subtotal FROM order_items WHERE order_id IN (`+ph+`) ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var orderID int
		var it domain.OrderItem
		if err := rows.Scan(&orderID, &it.ProductID, &it.VariantID, &it.Name, &it.Emoji,
			&it.Price, &it.Color, &it.Size, &it.Qty, &it.Subtotal); err != nil {
			return nil, err
		}
		out[orderID] = append(out[orderID], it)
	}
	return out, rows.Err()
}

func (r *sqlOrderRepo) UpdateStatus(id int, to string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := updateStatusTx(tx, id, to); err != nil {
		return err
	}
	return tx.Commit()
}

func updateStatusTx(tx *sql.Tx, id int, to string) error {
	var from string
	err := tx.QueryRow(`SELECT status FROM orders WHERE id = ?`, id).Scan(&from)
	if err == sql.ErrNoRows {
		return domain.NewError(domain.ErrNotFound, "pesanan %d tidak ditemukan", id)
	}
	if err != nil {
		return err
	}
	if !domain.CanTransition(from, to) {
		return domain.NewError(domain.ErrInvalidInput, "status pesanan tidak bisa diubah dari %s ke %s",
			domain.StatusLabel(from), domain.StatusLabel(to))
	}
	if to == domain.StatusCancelled {
		// Return reserved stock (variants deleted since then are skipped).
		if _, err := tx.Exec(`UPDATE product_variants SET stock = stock + (
				SELECT SUM(qty) FROM order_items oi WHERE oi.order_id = ? AND oi.variant_id = product_variants.id)
			WHERE id IN (SELECT variant_id FROM order_items WHERE order_id = ? AND variant_id IS NOT NULL)`,
			id, id); err != nil {
			return fmt.Errorf("return stock: %w", err)
		}
	}
	_, err = tx.Exec(`UPDATE orders SET status = ?, updated_at = ? WHERE id = ?`, to, time.Now().Unix(), id)
	return err
}

func (r *sqlOrderRepo) CancelExpired(cutoff time.Time) (int, error) {
	rows, err := r.db.Query(`SELECT id FROM orders WHERE status = ? AND created_at < ?`,
		domain.StatusPending, cutoff.Unix())
	if err != nil {
		return 0, err
	}
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()

	n := 0
	for _, id := range ids {
		if err := r.UpdateStatus(id, domain.StatusCancelled); err != nil {
			return n, fmt.Errorf("cancel order %d: %w", id, err)
		}
		n++
	}
	return n, nil
}

// revenueStatuses are statuses whose orders count as sales.
const revenueStatuses = `('dikonfirmasi', 'dikirim', 'selesai')`

func (r *sqlOrderRepo) Stats(now time.Time) (*domain.Stats, error) {
	now = now.In(domain.WIB)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, domain.WIB)
	s := &domain.Stats{CountByStatus: map[string]int{}}

	if err := r.db.QueryRow(`SELECT COALESCE(SUM(total), 0), COUNT(*) FROM orders
		WHERE status IN `+revenueStatuses+` AND created_at >= ?`, monthStart.Unix()).
		Scan(&s.MonthRevenue, &s.MonthOrders); err != nil {
		return nil, fmt.Errorf("month revenue: %w", err)
	}

	rows, err := r.db.Query(`SELECT status, COUNT(*) FROM orders GROUP BY status`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			rows.Close()
			return nil, err
		}
		s.CountByStatus[st] = n
	}
	rows.Close()

	// Top products over the last 90 days.
	rows, err = r.db.Query(`SELECT COALESCE(oi.product_id, 0), oi.name, SUM(oi.qty), SUM(oi.subtotal)
		FROM order_items oi JOIN orders o ON o.id = oi.order_id
		WHERE o.status IN `+revenueStatuses+` AND o.created_at >= ?
		GROUP BY COALESCE(oi.product_id, oi.name) ORDER BY SUM(oi.qty) DESC LIMIT 5`,
		now.AddDate(0, 0, -90).Unix())
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var t domain.TopProduct
		if err := rows.Scan(&t.ProductID, &t.Name, &t.Qty, &t.Revenue); err != nil {
			rows.Close()
			return nil, err
		}
		s.TopProducts = append(s.TopProducts, t)
	}
	rows.Close()

	rows, err = r.db.Query(`SELECT p.id, p.name, v.color, v.size, v.stock
		FROM product_variants v JOIN products p ON p.id = v.product_id
		WHERE p.active = 1 AND v.stock <= 2 ORDER BY v.stock, p.name LIMIT 10`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var l domain.LowStockVariant
		var v domain.Variant
		if err := rows.Scan(&l.ProductID, &l.Name, &v.Color, &v.Size, &l.Stock); err != nil {
			rows.Close()
			return nil, err
		}
		l.Variant = v.Label()
		s.LowStock = append(s.LowStock, l)
	}
	rows.Close()

	// Last 6 months, oldest first (months without sales show 0).
	for i := 5; i >= 0; i-- {
		start := monthStart.AddDate(0, -i, 0)
		end := start.AddDate(0, 1, 0)
		m := domain.MonthRevenue{Month: start.Format("2006-01")}
		if err := r.db.QueryRow(`SELECT COALESCE(SUM(total), 0), COUNT(*) FROM orders
			WHERE status IN `+revenueStatuses+` AND created_at >= ? AND created_at < ?`,
			start.Unix(), end.Unix()).Scan(&m.Revenue, &m.Orders); err != nil {
			return nil, err
		}
		s.Monthly = append(s.Monthly, m)
	}
	return s, nil
}
