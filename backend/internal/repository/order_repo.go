package repository

import (
	"database/sql"
	"fmt"
	"slices"
	"strconv"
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
	// If o.ClientKey was stored before, that order is returned instead.
	Create(o *domain.Order) (*domain.Order, error)
	FindByID(id int) (*domain.Order, error)
	// List returns matching orders, newest first; limit -1 means all.
	List(f domain.OrderFilter, limit int) ([]domain.Order, error)
	// CountByStatus counts matching orders per status, ignoring f.Status.
	CountByStatus(f domain.OrderFilter) (map[string]int, error)
	// Months returns the months ("2026-12") that have orders, newest first.
	Months() ([]string, error)
	// DeleteAll removes every order and returns how many there were. Order
	// numbers start at 1 again. With returnStock, the items of orders that
	// were not cancelled go back into stock.
	DeleteAll(returnStock bool) (int, error)
	// UpdateStatus moves an order to a new status, returning reserved stock
	// when it is cancelled. Invalid transitions return ErrInvalidInput.
	UpdateStatus(id int, to string) error
	// Cancel is UpdateStatus to cancelled, keeping the reason.
	Cancel(id int, reason string) error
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

	if o.ClientKey != "" {
		var id int
		err := tx.QueryRow(`SELECT id FROM orders WHERE client_key = ?`, o.ClientKey).Scan(&id)
		if err == nil {
			tx.Rollback() // frees the only connection for FindByID
			return r.FindByID(id)
		}
		if err != sql.ErrNoRows {
			return nil, fmt.Errorf("find client key: %w", err)
		}
	}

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
		delivery_method, zone_name, location, payment_method, subtotal, shipping_fee, total, status, client_key, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		o.CustomerName, o.CustomerPhone, o.Address, o.Note, o.DeliveryMethod, o.ZoneName, o.Location,
		o.PaymentMethod, o.Subtotal, o.ShippingFee, o.Total, o.Status, o.ClientKey, now.Unix(), now.Unix())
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

const orderCols = `id, customer_name, customer_phone, address, note, delivery_method, zone_name, location,
	payment_method, subtotal, shipping_fee, total, status, cancel_reason, created_at, updated_at`

func scanOrder(row interface{ Scan(...any) error }) (domain.Order, error) {
	var o domain.Order
	var created, updated int64
	err := row.Scan(&o.ID, &o.CustomerName, &o.CustomerPhone, &o.Address, &o.Note, &o.DeliveryMethod,
		&o.ZoneName, &o.Location, &o.PaymentMethod, &o.Subtotal, &o.ShippingFee, &o.Total, &o.Status, &o.CancelReason, &created, &updated)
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

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// orderWhere builds the WHERE clause (or "") of a filter.
func orderWhere(f domain.OrderFilter) (string, []any) {
	var conds []string
	var args []any
	add := func(cond string, a ...any) {
		conds = append(conds, cond)
		args = append(args, a...)
	}
	if f.Status != "" {
		add(`status = ?`, f.Status)
	}
	if f.Payment != "" {
		add(`payment_method = ?`, f.Payment)
	}
	if f.Delivery != "" {
		add(`delivery_method = ?`, f.Delivery)
	}
	if !f.Since.IsZero() {
		add(`created_at >= ?`, f.Since.Unix())
	}
	if !f.Until.IsZero() {
		add(`created_at < ?`, f.Until.Unix())
	}
	if f.Query != "" {
		like := `%` + likeEscaper.Replace(f.Query) + `%`
		match := []string{
			`customer_name LIKE ? ESCAPE '\'`,
			`id IN (SELECT order_id FROM order_items WHERE name LIKE ? ESCAPE '\')`,
		}
		matchArgs := []any{like, like}
		if id, err := strconv.Atoi(strings.TrimPrefix(f.Query, "#")); err == nil {
			match, matchArgs = append(match, `id = ?`), append(matchArgs, id)
		}
		if phone := phoneSearch(f.Query); phone != "" {
			match, matchArgs = append(match, `customer_phone LIKE ?`), append(matchArgs, `%`+phone+`%`)
		}
		add(`(`+strings.Join(match, ` OR `)+`)`, matchArgs...)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return ` WHERE ` + strings.Join(conds, ` AND `), args
}

// phoneSearch returns the digits to look for when q looks like a phone number.
// The 0 / 62 prefix is dropped because customers type either one. Fewer than
// four digits would match nearly every number, so those are not searched, and
// "6212" is taken as four digits of the number, not as the prefix plus "12".
func phoneSearch(q string) string {
	if strings.Trim(q, "0123456789 +-") != "" {
		return ""
	}
	d := strings.NewReplacer(" ", "", "+", "", "-", "").Replace(q)
	if len(d) < 4 {
		return ""
	}
	if strings.HasPrefix(d, "62") && len(d) >= 6 {
		return d[2:]
	}
	return strings.TrimPrefix(d, "0")
}

func (r *sqlOrderRepo) CountByStatus(f domain.OrderFilter) (map[string]int, error) {
	f.Status = ""
	where, args := orderWhere(f)
	rows, err := r.db.Query(`SELECT status, COUNT(*) FROM orders`+where+` GROUP BY status`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			return nil, err
		}
		counts[s] = n
	}
	return counts, rows.Err()
}

func (r *sqlOrderRepo) Months() ([]string, error) {
	rows, err := r.db.Query(`SELECT DISTINCT strftime('%Y-%m', created_at, 'unixepoch', '+7 hours') AS m
		FROM orders ORDER BY m DESC`) // WIB
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var months []string
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, err
		}
		months = append(months, m)
	}
	return months, rows.Err()
}

func (r *sqlOrderRepo) DeleteAll(returnStock bool) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if returnStock {
		if _, err := tx.Exec(`UPDATE product_variants SET stock = stock + COALESCE((
				SELECT SUM(oi.qty) FROM order_items oi JOIN orders o ON o.id = oi.order_id
				WHERE oi.variant_id = product_variants.id AND o.status <> ?), 0)`,
			domain.StatusCancelled); err != nil {
			return 0, fmt.Errorf("return stock: %w", err)
		}
	}
	// Items go too (ON DELETE CASCADE). The id column has no AUTOINCREMENT,
	// so an empty table numbers from 1.
	res, err := tx.Exec(`DELETE FROM orders`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), tx.Commit()
}

func (r *sqlOrderRepo) List(f domain.OrderFilter, limit int) ([]domain.Order, error) {
	where, args := orderWhere(f)
	rows, err := r.db.Query(`SELECT `+orderCols+` FROM orders`+where+
		` ORDER BY created_at DESC, id DESC LIMIT ?`, append(args, limit)...)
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
	for chunk := range slices.Chunk(ids, 500) { // SQLite limits the number of "?"
		if err := r.addItems(out, chunk); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *sqlOrderRepo) addItems(out map[int][]domain.OrderItem, ids []int) error {
	ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := r.db.Query(`SELECT order_id, COALESCE(product_id, 0), COALESCE(variant_id, 0), name, emoji,
		price, color, size, qty, subtotal FROM order_items WHERE order_id IN (`+ph+`) ORDER BY id`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var orderID int
		var it domain.OrderItem
		if err := rows.Scan(&orderID, &it.ProductID, &it.VariantID, &it.Name, &it.Emoji,
			&it.Price, &it.Color, &it.Size, &it.Qty, &it.Subtotal); err != nil {
			return err
		}
		out[orderID] = append(out[orderID], it)
	}
	return rows.Err()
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

func (r *sqlOrderRepo) Cancel(id int, reason string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := updateStatusTx(tx, id, domain.StatusCancelled); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE orders SET cancel_reason = ? WHERE id = ?`, reason, id); err != nil {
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
	rows, err := r.db.Query(`SELECT id, payment_method, delivery_method FROM orders WHERE status = ? AND created_at < ?`,
		domain.StatusPending, cutoff.Unix())
	if err != nil {
		return 0, err
	}
	var ids []int
	var reasons []string
	for rows.Next() {
		var id int
		var payment, delivery string
		if err := rows.Scan(&id, &payment, &delivery); err != nil {
			rows.Close()
			return 0, err
		}
		reason := "pesanan belum dikonfirmasi sampai batas waktu"
		// Outside orders may still be waiting for the shipping fee, not for money.
		if payment == domain.PaymentTransfer && delivery != domain.DeliveryOutside {
			reason = "pembayaran belum kami terima sampai batas waktu"
		}
		ids, reasons = append(ids, id), append(reasons, reason)
	}
	rows.Close()

	n := 0
	for i, id := range ids {
		if err := r.Cancel(id, reasons[i]); err != nil {
			return n, fmt.Errorf("cancel order %d: %w", id, err)
		}
		n++
	}
	return n, nil
}

// revenueStatuses is domain.RevenueStatuses as an SQL list.
var revenueStatuses = `('` + strings.Join(domain.RevenueStatuses, `', '`) + `')`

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
