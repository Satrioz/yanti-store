package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
)

const (
	SessionTTL        = 7 * 24 * time.Hour
	MinPasswordLength = 8
	maxLoginFailures  = 5
	loginLockout      = 15 * time.Minute
)

// ErrBadLogin is returned for a wrong username or password.
var ErrBadLogin = domain.NewError(domain.ErrInvalidInput, "username atau password salah")

// AuthService handles admin login and sessions.
type AuthService interface {
	// EnsureAdmin creates the first admin if none exists. Returns true if created.
	EnsureAdmin(username, password string) (bool, error)
	HasAdmin() (bool, error)
	// Login returns a new session token. key identifies the client (IP) for
	// rate limiting failed attempts.
	Login(username, password, key string) (token string, err error)
	Authenticate(token string) (*repository.Session, error) // nil, nil when invalid
	Logout(token string) error
	ChangePassword(adminID int, current, next string) error
}

type authService struct {
	repo repository.AdminRepository
	now  func() time.Time

	mu       sync.Mutex
	failures map[string]*loginFailures
}

type loginFailures struct {
	count int
	until time.Time
}

// NewAuthService creates an AuthService.
func NewAuthService(repo repository.AdminRepository) AuthService {
	return &authService{repo: repo, now: time.Now, failures: map[string]*loginFailures{}}
}

var dummyHash = sync.OnceValue(func() []byte {
	h, _ := bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)
	return h
})

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func validatePassword(pw string) error {
	if utf8.RuneCountInString(pw) < MinPasswordLength {
		return invalid("password minimal %d karakter", MinPasswordLength)
	}
	if len(pw) > 72 { // bcrypt limit
		return invalid("password maksimal 72 karakter")
	}
	return nil
}

func (s *authService) HasAdmin() (bool, error) {
	n, err := s.repo.Count()
	return n > 0, err
}

func (s *authService) EnsureAdmin(username, password string) (bool, error) {
	if has, err := s.HasAdmin(); err != nil || has {
		return false, err
	}
	username = strings.TrimSpace(username)
	if username == "" {
		username = "admin"
	}
	if err := validatePassword(password); err != nil {
		return false, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return false, err
	}
	return true, s.repo.Create(username, string(hash))
}

func (s *authService) locked(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.failures[key]
	return f != nil && f.count >= maxLoginFailures && s.now().Before(f.until)
}

func (s *authService) recordFailure(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.failures[key]
	if f == nil || s.now().After(f.until) {
		f = &loginFailures{}
		s.failures[key] = f
	}
	f.count++
	f.until = s.now().Add(loginLockout)
}

func (s *authService) Login(username, password, key string) (string, error) {
	if s.locked(key) {
		return "", domain.NewError(domain.ErrInvalidInput,
			"terlalu banyak percobaan gagal, coba lagi dalam 15 menit")
	}
	admin, err := s.repo.FindByUsername(strings.TrimSpace(username))
	if err != nil {
		return "", err
	}
	if admin == nil {
		// Same work as a real check, so timing doesn't reveal valid usernames.
		bcrypt.CompareHashAndPassword(dummyHash(), []byte(password))
		s.recordFailure(key)
		return "", ErrBadLogin
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		s.recordFailure(key)
		return "", ErrBadLogin
	}
	s.mu.Lock()
	delete(s.failures, key)
	s.mu.Unlock()

	token := randomToken()
	now := s.now()
	_ = s.repo.DeleteExpiredSessions(now)
	if err := s.repo.CreateSession(hashToken(token), admin.ID, randomToken(), now.Add(SessionTTL)); err != nil {
		return "", err
	}
	return token, nil
}

func (s *authService) Authenticate(token string) (*repository.Session, error) {
	if token == "" {
		return nil, nil
	}
	return s.repo.FindSession(hashToken(token), s.now())
}

func (s *authService) Logout(token string) error {
	if token == "" {
		return nil
	}
	return s.repo.DeleteSession(hashToken(token))
}

func (s *authService) ChangePassword(adminID int, current, next string) error {
	admin, err := s.repo.FindByID(adminID)
	if err != nil {
		return err
	}
	if admin == nil {
		return errors.New("admin not found")
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(current)) != nil {
		return invalid("password lama salah")
	}
	if err := validatePassword(next); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.SetPassword(adminID, string(hash)); err != nil {
		return err
	}
	// Log out every other device.
	return s.repo.DeleteSessionsFor(adminID)
}
