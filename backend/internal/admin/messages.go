package admin

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"

	"github.com/Satrioz/yanti-store/internal/domain"
	"github.com/Satrioz/yanti-store/internal/service"
)

// chatMessage is the WhatsApp message offered on the order page.
type chatMessage struct {
	Label string // button text
	Text  string
}

// orderChat returns the message that fits the order's current step: the bill
// while it is pending, then an update after every status change.
//
// Keep emoji out of these texts: WhatsApp Desktop garbles them in wa.me links.
func orderChat(o *domain.Order, info domain.StoreSettings) chatMessage {
	transfer := o.PaymentMethod == domain.PaymentTransfer
	outside := o.DeliveryMethod == domain.DeliveryOutside
	total := domain.FormatRupiah(o.Total)
	hello := fmt.Sprintf("Assalamu'alaikum %s,\n\n", o.CustomerName)

	switch o.Status {
	case domain.StatusPending:
		intro := hello + fmt.Sprintf("Terima kasih sudah memesan di %s. Ini rincian pesanan Anda:\n\n", info.Name) +
			orderSummary(o) + "\n\n"
		switch {
		case outside:
			return chatMessage{"Kirim rincian pesanan", intro +
				"Ongkir ke alamat Anda sedang kami cek. Mohon jangan transfer dulu, " +
				"kami kabari total akhir dan cara bayarnya di chat ini."}
		case transfer:
			return chatMessage{"Kirim rincian & tagihan", intro + paymentRequest(o, info)}
		default:
			return chatMessage{"Kirim rincian pesanan", intro +
				"*Pembayaran: " + domain.PaymentLabel(o.PaymentMethod) + "*\n" +
				"Siapkan uang " + total + " saat menerima barang.\n\n" +
				"Kalau pesanannya sudah benar, mohon balas YA supaya kami siapkan."}
		}

	case domain.StatusConfirmed:
		if transfer {
			return chatMessage{"Kabari pembayaran diterima", hello + fmt.Sprintf(
				"Pembayaran untuk pesanan #%d sudah kami terima. Pesanan Anda sedang kami siapkan, "+
					"nanti kami kabari lagi. Terima kasih.", o.ID)}
		}
		return chatMessage{"Kabari pesanan disiapkan", hello + fmt.Sprintf(
			"Pesanan #%d sudah dikonfirmasi dan sedang kami siapkan. "+
				"Total yang dibayar saat menerima barang: %s. Terima kasih.", o.ID, total)}

	case domain.StatusShipped:
		text := fmt.Sprintf("Pesanan #%d sudah kami kirim ke alamat Anda.", o.ID)
		label := "Kabari pesanan dikirim"
		if o.DeliveryMethod == domain.DeliveryPickup {
			label = "Kabari pesanan siap diambil"
			text = fmt.Sprintf("Pesanan #%d sudah siap diambil di toko.", o.ID)
			if info.Address != "" {
				text += "\nAlamat: " + info.Address
			}
			if info.Hours != "" {
				text += "\nJam buka: " + info.Hours
			}
		}
		if !transfer {
			text += "\n\nMohon siapkan uang " + total + "."
		}
		return chatMessage{label, hello + text + "\n\nTerima kasih."}

	case domain.StatusDone:
		return chatMessage{"Kirim ucapan terima kasih", hello + fmt.Sprintf(
			"Pesanan #%d sudah selesai. Terima kasih sudah belanja di %s. "+
				"Kalau ada kendala dengan barangnya, kabari kami di chat ini.", o.ID, info.Name)}

	default: // cancelled
		text := fmt.Sprintf("Mohon maaf, pesanan #%d di %s dibatalkan.", o.ID, info.Name)
		if o.CancelReason != "" {
			text += "\nAlasan: " + o.CancelReason
		}
		return chatMessage{"Kabari pesanan dibatalkan", hello + text +
			"\n\nKalau masih berminat atau ada pertanyaan, silakan balas chat ini."}
	}
}

var waBold = regexp.MustCompile(`\*([^*\n]+)\*`)

// waPreview shows a message the way WhatsApp does: *text* becomes bold.
func waPreview(text string) template.HTML {
	return template.HTML(waBold.ReplaceAllString(template.HTMLEscapeString(text), "<b>$1</b>"))
}

// orderSummary lists the items, costs and delivery of an order.
func orderSummary(o *domain.Order) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*Pesanan #%d*\n", o.ID)
	for i, it := range o.Items {
		fmt.Fprintf(&b, "%d. %s", i+1, it.Name)
		if v := (domain.Variant{Color: it.Color, Size: it.Size}).Label(); v != "" {
			fmt.Fprintf(&b, " (%s)", v)
		}
		fmt.Fprintf(&b, "\n%d x %s = %s\n", it.Qty, domain.FormatRupiah(it.Price), domain.FormatRupiah(it.Subtotal))
	}
	fmt.Fprintf(&b, "\nSubtotal: %s\n", domain.FormatRupiah(o.Subtotal))
	switch {
	case o.DeliveryMethod == domain.DeliveryPickup:
		fmt.Fprintf(&b, "*Total: %s*\n", domain.FormatRupiah(o.Total))
	case o.DeliveryMethod == domain.DeliveryOutside:
		fmt.Fprintf(&b, "Ongkir: sedang dicek\n*Total sementara: %s*\n", domain.FormatRupiah(o.Total))
	case o.ShippingFee == 0:
		fmt.Fprintf(&b, "Ongkir: gratis\n*Total: %s*\n", domain.FormatRupiah(o.Total))
	default:
		fmt.Fprintf(&b, "Ongkir: %s\n*Total: %s*\n", domain.FormatRupiah(o.ShippingFee), domain.FormatRupiah(o.Total))
	}

	delivery := domain.DeliveryLabel(o.DeliveryMethod)
	if o.DeliveryMethod == domain.DeliveryOutside {
		delivery = "Luar daerah"
	}
	if o.ZoneName != "" {
		delivery += ", " + o.ZoneName
	}
	b.WriteString("\nPengiriman: " + delivery)
	if o.Address != "" && o.DeliveryMethod != domain.DeliveryPickup {
		b.WriteString("\nAlamat: " + o.Address)
	}
	if o.Location == domain.LocationViaWA {
		b.WriteString("\nLokasi: mohon kirim titik lokasinya di chat ini kalau belum")
	}
	return b.String()
}

// paymentRequest asks the customer to transfer the total.
func paymentRequest(o *domain.Order, info domain.StoreSettings) string {
	account := "Rekening / QRIS kami kirim setelah pesan ini."
	if info.BankInfo != "" {
		account = "Bayar ke:\n" + info.BankInfo
	}
	return fmt.Sprintf("*Pembayaran: %s*\nJumlah: %s\n%s\n\n"+
		"Mohon bayar sebelum %s WIB, lalu kirim bukti pembayarannya di chat ini. "+
		"Pesanan kami proses setelah pembayaran diterima.",
		domain.PaymentLabel(o.PaymentMethod), domain.FormatRupiah(o.Total), account, payBy(o.CreatedAt))
}

// payBy is the payment deadline told to the customer.
func payBy(created time.Time) string { return deadline(created, service.PaymentTTL) }

// expiresAt is when an unconfirmed order is cancelled automatically.
func expiresAt(created time.Time) string { return deadline(created, service.PendingOrderTTL) }

func deadline(created time.Time, ttl time.Duration) string {
	return created.Add(ttl).In(domain.WIB).Format("02/01 15:04")
}

// orderStatusLabel is StatusLabel, but says what a pending order waits for.
func orderStatusLabel(o domain.Order) string {
	if o.Status != domain.StatusPending {
		return domain.StatusLabel(o.Status)
	}
	if o.PaymentMethod == domain.PaymentTransfer {
		return "Menunggu pembayaran"
	}
	return "Menunggu konfirmasi"
}
