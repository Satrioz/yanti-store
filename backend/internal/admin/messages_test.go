package admin

import (
	"strings"
	"testing"
	"time"

	"github.com/Satrioz/yanti-store/internal/domain"
)

func TestWAPreview(t *testing.T) {
	if got := waPreview("*Total* <i>*x*</i>"); got != "<b>Total</b> &lt;i&gt;<b>x</b>&lt;/i&gt;" {
		t.Errorf("got %s", got)
	}
}

func TestPeriodRange(t *testing.T) {
	// 24 Dec 18:30 UTC is already 25 Dec 01:30 in the store.
	now := time.Date(2026, 12, 24, 18, 30, 0, 0, time.UTC)
	show := func(t time.Time) string {
		if t.IsZero() {
			return "-"
		}
		return t.Format("2006-01-02 15:04 -0700")
	}
	for period, want := range map[string][2]string{
		"hari":    {"2026-12-25 00:00 +0700", "-"},
		"7":       {"2026-12-19 00:00 +0700", "-"},
		"30":      {"2026-11-26 00:00 +0700", "-"},
		"2026-12": {"2026-12-01 00:00 +0700", "2027-01-01 00:00 +0700"},
		"":        {"-", "-"},
	} {
		since, until := periodRange(period, now)
		if got := [2]string{show(since), show(until)}; got != want {
			t.Errorf("%q: %v, want %v", period, got, want)
		}
	}
}

func TestWriteOrderCSV(t *testing.T) {
	var b strings.Builder
	at := time.Date(2026, 12, 24, 18, 30, 0, 0, time.UTC)
	items := []domain.OrderItem{{Name: "Koko; biru", Size: "S", Qty: 2}}
	writeOrderCSV(&b, []domain.Order{
		{ID: 1, CustomerName: "=1+1", CustomerPhone: "081234567890", Items: items, Total: 5000, Status: domain.StatusDone, Note: "jam 5", Location: "-5.1,105.2", CreatedAt: at},
		{ID: 2, CustomerName: "Budi", CustomerPhone: "081234567890", Total: 7000, Status: domain.StatusCancelled, CreatedAt: at},
	})
	lines := strings.Split(b.String(), "\r\n")
	if !strings.HasPrefix(lines[1], `1;2026-12-25;01:30;'=1+1;0812-3456-7890;"Koko; biru (S) x2";2;0;0;5000;5000;`) {
		t.Errorf("row 1: %s", lines[1])
	}
	if !strings.Contains(lines[1], ";https://www.google.com/maps?q=-5.1,105.2;jam 5;Selesai;") {
		t.Errorf("location or note missing: %s", lines[1])
	}
	if !strings.Contains(lines[2], ";7000;0;") {
		t.Errorf("cancelled order must not count as revenue: %s", lines[2])
	}
}

func TestOrderChat(t *testing.T) {
	info := domain.StoreSettings{Name: "Yanti Store", Address: "Jl. Toko 1", BankInfo: "BRI 123 a.n. Yanti"}
	order := func(status, delivery, payment string) *domain.Order {
		return &domain.Order{
			ID: 7, CustomerName: "Siti", Status: status, DeliveryMethod: delivery, PaymentMethod: payment,
			CancelReason: "stok rusak",
			Subtotal:     215000, ShippingFee: 10000, Total: 225000, Address: "Jl. Mawar",
			CreatedAt: time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC),
			Items:     []domain.OrderItem{{Name: "Koko", Color: "Maroon", Size: "S", Qty: 1, Price: 215000, Subtotal: 215000}},
		}
	}
	const cod, transfer = domain.PaymentCOD, domain.PaymentTransfer
	tests := []struct {
		name      string
		o         *domain.Order
		want, not []string
	}{
		{"transfer bill", order(domain.StatusPending, domain.DeliveryLocal, transfer),
			[]string{"#7", "Koko", "Rp 225.000", "BRI 123", "25/12 10:00", "bukti"}, []string{"sudah kami terima"}},
		{"cod", order(domain.StatusPending, domain.DeliveryLocal, cod),
			[]string{"#7", "Rp 225.000", "COD", "YA"}, []string{"BRI 123", "bukti"}},
		{"outside: no bill before shipping is known", order(domain.StatusPending, domain.DeliveryOutside, transfer),
			[]string{"jangan transfer dulu", "Total sementara"}, []string{"BRI 123"}},
		{"paid", order(domain.StatusConfirmed, domain.DeliveryLocal, transfer),
			[]string{"Pembayaran", "sudah kami terima"}, []string{"BRI 123"}},
		{"cod confirmed", order(domain.StatusConfirmed, domain.DeliveryLocal, cod),
			[]string{"dikonfirmasi", "Rp 225.000"}, []string{"kami terima"}},
		{"pickup ready", order(domain.StatusShipped, domain.DeliveryPickup, transfer),
			[]string{"siap diambil", "Jl. Toko 1"}, []string{"siapkan uang"}},
		{"cod shipped", order(domain.StatusShipped, domain.DeliveryLocal, cod),
			[]string{"kami kirim", "siapkan uang Rp 225.000"}, nil},
		{"cancelled", order(domain.StatusCancelled, domain.DeliveryLocal, transfer),
			[]string{"dibatalkan", "Alasan: stok rusak"}, []string{"BRI 123"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := orderChat(tt.o, info)
			for _, w := range tt.want {
				if !strings.Contains(got.Text, w) {
					t.Errorf("missing %q in:\n%s", w, got.Text)
				}
			}
			for _, w := range tt.not {
				if strings.Contains(got.Text, w) {
					t.Errorf("unexpected %q in:\n%s", w, got.Text)
				}
			}
		})
	}

	info.BankInfo = ""
	got := orderChat(order(domain.StatusPending, domain.DeliveryLocal, transfer), info).Text
	if !strings.Contains(got, "kami kirim setelah pesan ini") {
		t.Errorf("bill without bank info:\n%s", got)
	}
}
