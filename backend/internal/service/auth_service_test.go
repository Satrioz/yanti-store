package service

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Satrioz/yanti-store/internal/db"
	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/repository"
)

func newAuth(t *testing.T) *authService {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return NewAuthService(repository.NewAdminRepository(conn)).(*authService)
}

func TestAuth_LoginLogout(t *testing.T) {
	a := newAuth(t)
	if _, err := a.EnsureAdmin("admin", "short"); err == nil {
		t.Fatal("short password accepted")
	}
	created, err := a.EnsureAdmin("admin", "rahasia123")
	if err != nil || !created {
		t.Fatalf("EnsureAdmin: %v %v", created, err)
	}
	if created, _ := a.EnsureAdmin("other", "rahasia123"); created {
		t.Fatal("second admin created by EnsureAdmin")
	}

	if _, err := a.Login("admin", "salah", "ip"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("wrong password: %v", err)
	}
	token, err := a.Login("admin", "rahasia123", "ip")
	if err != nil {
		t.Fatal(err)
	}
	s, err := a.Authenticate(token)
	if err != nil || s == nil || s.Username != "admin" || s.CSRFToken == "" {
		t.Fatalf("Authenticate = %+v, %v", s, err)
	}
	if s, _ := a.Authenticate(token + "x"); s != nil {
		t.Fatal("tampered token accepted")
	}
	a.Logout(token)
	if s, _ := a.Authenticate(token); s != nil {
		t.Fatal("session alive after logout")
	}
}

func TestAuth_SessionExpires(t *testing.T) {
	a := newAuth(t)
	a.EnsureAdmin("admin", "rahasia123")
	token, _ := a.Login("admin", "rahasia123", "ip")
	a.now = func() time.Time { return time.Now().Add(SessionTTL + time.Minute) }
	if s, _ := a.Authenticate(token); s != nil {
		t.Fatal("expired session accepted")
	}
}

func TestAuth_LockoutAfterFailures(t *testing.T) {
	a := newAuth(t)
	a.EnsureAdmin("admin", "rahasia123")
	for i := 0; i < maxLoginFailures; i++ {
		a.Login("admin", "salah", "1.2.3.4")
	}
	_, err := a.Login("admin", "rahasia123", "1.2.3.4")
	if err == nil || !strings.Contains(err.Error(), "terlalu banyak") {
		t.Fatalf("not locked out: %v", err)
	}
	if _, err := a.Login("admin", "rahasia123", "5.6.7.8"); err != nil {
		t.Fatalf("other IP locked out too: %v", err)
	}
}

func TestAuth_ChangePasswordLogsOutEverywhere(t *testing.T) {
	a := newAuth(t)
	a.EnsureAdmin("admin", "rahasia123")
	token, _ := a.Login("admin", "rahasia123", "ip")
	s, _ := a.Authenticate(token)
	if err := a.ChangePassword(s.AdminID, "salah", "barubaru1"); err == nil {
		t.Fatal("wrong current password accepted")
	}
	if err := a.ChangePassword(s.AdminID, "rahasia123", "barubaru1"); err != nil {
		t.Fatal(err)
	}
	if s, _ := a.Authenticate(token); s != nil {
		t.Fatal("old session still valid")
	}
	if _, err := a.Login("admin", "barubaru1", "ip"); err != nil {
		t.Fatal(err)
	}
}

func TestImage_SaveResizesAndRotates(t *testing.T) {
	dir := t.TempDir()
	svc := NewImageService(dir, "/uploads")

	// 2000×1000 landscape JPEG with EXIF orientation 6 (rotate 90° CW).
	img := image.NewRGBA(image.Rect(0, 0, 2000, 1000))
	for y := 0; y < 1000; y++ {
		for x := 0; x < 2000; x++ {
			img.Set(x, y, color.RGBA{200, 100, 150, 255})
		}
	}
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, nil)
	data := withOrientation(buf.Bytes(), 6)

	full, thumb, err := svc.Save(7, bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]image.Point{full: {600, 1200}, thumb: {200, 400}} {
		f, err := os.Open(filepath.Join(dir, strings.TrimPrefix(path, "/uploads/")))
		if err != nil {
			t.Fatal(err)
		}
		cfg, _, err := image.DecodeConfig(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Width != want.X || cfg.Height != want.Y {
			t.Errorf("%s: %dx%d, want %dx%d", path, cfg.Width, cfg.Height, want.X, want.Y)
		}
	}

	svc.Delete(full, thumb, "/uploads/../../etc/passwd")
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("files left after delete: %d", len(entries))
	}

	if _, _, err := svc.Save(7, strings.NewReader("bukan gambar")); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("non-image: err = %v", err)
	}
}

// withOrientation inserts a minimal EXIF APP1 segment after the SOI marker.
func withOrientation(jpg []byte, o uint16) []byte {
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, // header, IFD at 8
		0, 1, // 1 entry
		0x01, 0x12, 0, 3, 0, 0, 0, 1, byte(o >> 8), byte(o), 0, 0, // Orientation SHORT
		0, 0, 0, 0} // next IFD
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := []byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	out := append([]byte{}, jpg[:2]...)
	out = append(out, seg...)
	out = append(out, payload...)
	return append(out, jpg[2:]...)
}
