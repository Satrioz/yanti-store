package repository

import (
	"database/sql"
	"time"
)

// Admin is a store administrator account.
type Admin struct {
	ID           int
	Username     string
	PasswordHash string
}

// Session is a logged-in admin session.
type Session struct {
	AdminID   int
	Username  string
	CSRFToken string
	ExpiresAt time.Time
}

// AdminRepository stores admin accounts and login sessions.
type AdminRepository interface {
	Count() (int, error)
	FindByUsername(username string) (*Admin, error) // nil, nil when missing
	FindByID(id int) (*Admin, error)
	Create(username, passwordHash string) error
	SetPassword(id int, passwordHash string) error

	CreateSession(tokenHash string, adminID int, csrf string, expires time.Time) error
	FindSession(tokenHash string, now time.Time) (*Session, error) // nil, nil when missing/expired
	DeleteSession(tokenHash string) error
	DeleteSessionsFor(adminID int) error
	DeleteExpiredSessions(now time.Time) error
}

type sqlAdminRepo struct{ db *sql.DB }

// NewAdminRepository returns a SQLite-backed AdminRepository.
func NewAdminRepository(db *sql.DB) AdminRepository { return &sqlAdminRepo{db: db} }

func (r *sqlAdminRepo) Count() (int, error) {
	var n int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM admins`).Scan(&n)
	return n, err
}

func (r *sqlAdminRepo) find(where string, arg any) (*Admin, error) {
	var a Admin
	err := r.db.QueryRow(`SELECT id, username, password_hash FROM admins WHERE `+where, arg).
		Scan(&a.ID, &a.Username, &a.PasswordHash)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *sqlAdminRepo) FindByUsername(username string) (*Admin, error) {
	return r.find(`username = ?`, username)
}

func (r *sqlAdminRepo) FindByID(id int) (*Admin, error) { return r.find(`id = ?`, id) }

func (r *sqlAdminRepo) Create(username, passwordHash string) error {
	_, err := r.db.Exec(`INSERT INTO admins (username, password_hash, created_at) VALUES (?, ?, ?)`,
		username, passwordHash, time.Now().Unix())
	return err
}

func (r *sqlAdminRepo) SetPassword(id int, passwordHash string) error {
	_, err := r.db.Exec(`UPDATE admins SET password_hash = ? WHERE id = ?`, passwordHash, id)
	return err
}

func (r *sqlAdminRepo) CreateSession(tokenHash string, adminID int, csrf string, expires time.Time) error {
	_, err := r.db.Exec(`INSERT INTO sessions (token_hash, admin_id, csrf_token, expires_at) VALUES (?, ?, ?, ?)`,
		tokenHash, adminID, csrf, expires.Unix())
	return err
}

func (r *sqlAdminRepo) FindSession(tokenHash string, now time.Time) (*Session, error) {
	var s Session
	var exp int64
	err := r.db.QueryRow(`SELECT s.admin_id, a.username, s.csrf_token, s.expires_at
		FROM sessions s JOIN admins a ON a.id = s.admin_id
		WHERE s.token_hash = ? AND s.expires_at > ?`, tokenHash, now.Unix()).
		Scan(&s.AdminID, &s.Username, &s.CSRFToken, &exp)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.ExpiresAt = time.Unix(exp, 0)
	return &s, nil
}

func (r *sqlAdminRepo) DeleteSession(tokenHash string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (r *sqlAdminRepo) DeleteSessionsFor(adminID int) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE admin_id = ?`, adminID)
	return err
}

func (r *sqlAdminRepo) DeleteExpiredSessions(now time.Time) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix())
	return err
}
