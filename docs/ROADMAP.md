# Roadmap Developer — Yanti Store

Daftar pekerjaan berikutnya, diurutkan dari yang paling berdampak untuk toko. Ringkasan
untuk pengunjung ada di [README.md](../README.md); cara kerja kode ada di
[DEVELOPER.md](DEVELOPER.md).

**Ukuran:** S = ≤ 1 hari · M = 2–4 hari · L = ≥ 1 minggu.
**Status:** ⬜ belum · 🟨 sedang dikerjakan · ✅ selesai.
Ubah status di file ini dalam PR yang sama dengan pekerjaannya.

| # | Pekerjaan | Tahap | Ukuran | Status |
|---|---|---|---|---|
| 1 | [Deploy & data asli](#1-deploy--data-asli) | Peluncuran | S | ⬜ |
| 2 | [CI di GitHub Actions](#2-ci-di-github-actions) | Peluncuran | S | ⬜ |
| 3 | [Tes end-to-end frontend](#3-tes-end-to-end-frontend) | Peluncuran | M | ⬜ |
| 4 | [Backup ke luar server](#4-backup-ke-luar-server) | Peluncuran | S | ⬜ |
| 5 | [Notifikasi pesanan baru (Telegram)](#5-notifikasi-pesanan-baru-telegram) | v0.3 | M | ⬜ |
| 6 | [Beberapa foto per produk](#6-beberapa-foto-per-produk) | v0.3 | M | ⬜ |
| 7 | [Harga coret / promo](#7-harga-coret--promo) | v0.3 | S | ⬜ |
| 8 | [Teks "Tentang Kami" dari admin](#8-teks-tentang-kami-dari-admin) | v0.3 | S | ⬜ |
| 9 | [Lacak pesanan & resi](#9-lacak-pesanan--resi) | v0.4 | M | ⬜ |
| 10 | [Pembayaran QRIS otomatis](#10-pembayaran-qris-otomatis) | v0.4 | L | ⬜ |
| 11 | [Akun staf admin](#11-akun-staf-admin) | v0.4 | M | ⬜ |
| 12 | [Coba warna lipstik (kamera)](#12-coba-warna-lipstik-kamera) | Nanti | L | ⬜ |
| — | [Utang teknis kecil](#utang-teknis-kecil) | Kapan saja | S | ⬜ |

---

## Peluncuran

### 1. Deploy & data asli
**Tujuan:** toko bisa dibuka pembeli dari internet.

- Ikuti [deploy/DEPLOY.md](../deploy/DEPLOY.md) (VPS + Caddy, atau Docker).
- Env production: `PUBLIC_URL=https://…`, `TRUST_PROXY=1`, `ADMIN_PASSWORD` (jalan pertama).
- Pemilik toko mengisi di admin → Pengaturan: nomor WA asli, alamat, jam buka, link Maps,
  info rekening, zona ongkir. Ganti stok contoh dan unggah foto asli.
- Ambil ulang `docs/screenshots/` dari toko asli.

**Selesai bila:** link `/produk/{id}` yang dibagikan di WA menampilkan foto + harga; pesanan
uji sampai ke WA toko; peringatan "nomor WA contoh" di admin sudah hilang.

### 2. CI di GitHub Actions
**Tujuan:** setiap PR otomatis dicek sebelum digabung.

- `.github/workflows/ci.yml`: Go sesuai `go.mod`, `working-directory: backend`, lalu jalankan
  `test -z "$(gofmt -l .)"`, `go vet ./...`, `go test -race ./...`, dan
  `CGO_ENABLED=0 go build ./cmd/server`.
- Tambahkan job tes #3 setelah tes itu ada.
- Aktifkan branch protection di `main`: wajib lulus CI.

**Selesai bila:** PR dengan `gofmt` atau tes yang gagal tidak bisa di-merge.

### 3. Tes end-to-end frontend
**Tujuan:** alur belanja tidak diam-diam rusak; frontend sekarang hanya dicek manual.

- Folder `tests/e2e/` dengan Playwright (`@playwright/test`). Jalankan server dengan
  `DATA_DIR` sementara + `ADMIN_PASSWORD` tetap, lalu uji di viewport HP 375px.
- Skenario minimal (sama dengan checklist manual di DEVELOPER.md):
  1. Katalog tampil 32 produk seed; filter brand lewat panel **Filter** di HP.
  2. Varian habis dicoret; stok mengikuti varian yang dipilih.
  3. Keranjang → form pesan kosong → error tampil di bawah kolom.
  4. Pesanan lengkap → `window.open` ke `wa.me` berisi total & ongkir.
  5. Wishlist → link `?wishlist=` dibuka di context baru → produk kembali.
  6. Admin: login, konfirmasi pesanan, unggah foto, arsipkan → toko ikut berubah.
  7. Offline: beranda tetap terbuka (service worker).
  8. Tidak ada `pageerror`.
- Tambahkan ke CI (#2) dengan `npx playwright install --with-deps chromium`.

**Selesai bila:** `npx playwright test` hijau di lokal dan di CI.

### 4. Backup ke luar server
**Tujuan:** data tidak hilang kalau disk VPS rusak. Backup harian sekarang masih di disk yang
sama (`data/backups/`).

- Opsi paling sederhana: cron/systemd timer di VPS yang menyalin backup terbaru ke object
  storage (S3-compatible, mis. Cloudflare R2 / Backblaze B2) dengan `rclone`.
  Tidak perlu mengubah kode Go.
- Tulis langkahnya di `deploy/DEPLOY.md`, termasuk cara **restore** (uji sekali).

**Selesai bila:** ada salinan backup di luar server, dan restore pernah dicoba.

---

## v0.3

### 5. Notifikasi pesanan baru (Telegram)
**Tujuan:** pemilik langsung tahu ada pesanan, tidak perlu membuka admin.
Telegram Bot API gratis; WhatsApp Business API berbayar dan butuh verifikasi bisnis.

- Pengaturan baru (tabel `settings`): `telegram_bot_token`, `telegram_chat_id`, diisi di
  admin → Pengaturan, dengan tombol **Kirim pesan uji**. Token jangan pernah dikirim balik
  ke browser (tampilkan `••••` bila sudah terisi).
- `internal/service/notify_service.go`: `NotifyNewOrder(order)` → `POST
  https://api.telegram.org/bot<token>/sendMessage`. Isi: nomor pesanan, nama, total, cara
  kirim/bayar, link `/admin/orders/{id}`.
- Dipanggil setelah transaksi pesanan berhasil, **di goroutine** dengan timeout 10 detik;
  kegagalan hanya di-log, tidak membatalkan pesanan.
- Opsional: ringkasan pagi (jumlah pesanan menunggu) dari `runJobs`.

**Selesai bila:** pesanan dari toko memunculkan pesan di Telegram pemilik dalam beberapa
detik; Telegram mati tidak mengganggu pembuatan pesanan.

### 6. Beberapa foto per produk
**Tujuan:** pembeli bisa melihat depan/belakang/detail bahan.

- Migrasi `0002_product_images.sql`: tabel `product_images(id, product_id FK cascade,
  image, thumb, sort_order)`. Pindahkan isi `products.image/thumb` ke tabel baru;
  kolom lama tetap ada sebagai foto utama (urutan pertama) supaya OG & thumbnail tidak
  berubah.
- Admin (`templates/product.html`): unggah beberapa file (`multiple`), urutkan (naik/turun),
  hapus satu-satu. Batas mis. 6 foto per produk.
- API: `images: [{image, thumb}]` di produk.
- Toko: galeri geser (scroll-snap CSS, tanpa library) di modal produk, titik penanda
  halaman, gambar selain yang pertama `loading="lazy"`.

**Selesai bila:** produk dengan 3 foto bisa digeser di HP; produk lama tetap tampil normal.

### 7. Harga coret / promo
**Tujuan:** menampilkan diskon dengan jelas tanpa mengubah cara pesan.

- Migrasi: `products.compare_price INTEGER NULL` (harga sebelum diskon).
  Validasi di `product_service.go`: kosong, atau lebih besar dari `price`.
- Toko: harga lama dicoret di kartu, list, dan modal, plus label "Hemat 20%".
  Filter/urutan tetap memakai `price`.
- Label "Promo" (`domain.Badges`) bisa otomatis tampil bila `compare_price` terisi.
- Pesanan & pesan WA memakai `price` (harga yang benar-benar dibayar).

**Selesai bila:** produk promo terlihat dicoret di semua tampilan; total pesanan benar.

### 8. Teks "Tentang Kami" dari admin
**Tujuan:** pemilik bisa mengubah teks toko tanpa mengedit HTML. Teks di bagian
`#tentang` pada `frontend/index.html` sekarang masih tertulis tetap.

- Key `settings`: `about` (teks biasa, maks. ±600 karakter), di admin → Pengaturan.
- `/api/v1/store` mengirim `about`; `StoreService.renderInto()` mengisinya dengan
  `textContent` (bukan HTML). Baris baru → paragraf.

**Selesai bila:** mengubah teks di admin langsung mengubah beranda.

---

## v0.4

### 9. Lacak pesanan & resi
**Tujuan:** pembeli bisa melihat status pesanannya sendiri tanpa menanyakan lewat WA.

- Sengaja tidak ada lookup pesanan publik berdasarkan ID atau nomor HP (data pribadi).
  Pakai token acak: kolom `orders.public_token` (≥ 128 bit, `crypto/rand`), dibuat saat
  pesanan dibuat.
- Halaman `GET /pesanan/{token}` (server-rendered): status, daftar barang, total, cara
  kirim. **Tanpa** alamat lengkap dan nomor HP. Header `Cache-Control: no-store` dan
  `noindex`.
- Link dimasukkan ke pesan WA pesanan dan tampil di modal sukses.
- Admin: saat status **dikirim**, isian opsional `kurir` + `nomor resi` (luar daerah);
  halaman pelacakan menampilkannya.

**Selesai bila:** link di pesan WA menampilkan status terbaru; token yang salah → 404.

### 10. Pembayaran QRIS otomatis
**Tujuan:** pembayaran transfer terkonfirmasi otomatis. Kerjakan **hanya bila** transfer
manual mulai merepotkan, karena ada biaya per transaksi dan perlu verifikasi usaha.

- Pilih penyedia (Midtrans / Xendit); simpan server key di env, bukan di database.
- Status baru `dibayar` di antara `menunggu` dan `dikonfirmasi`, lewat migrasi dan tabel
  transisi di `domain/order.go`.
- Buat transaksi saat pesanan `transfer` dibuat; tampilkan QR di modal sukses.
- Webhook `POST /api/v1/payments/webhook`: **verifikasi signature**, idempotent
  (notifikasi bisa datang berkali-kali), cocokkan nominal dengan `orders.total`.
- Auto-cancel 24 jam tetap berlaku untuk yang belum dibayar.

**Selesai bila:** bayar QRIS di sandbox mengubah status pesanan otomatis; webhook palsu
ditolak.

### 11. Akun staf admin
**Tujuan:** pemilik bisa memberi akses ke karyawan tanpa membagikan password utama.

- Kolom `admins.role`: `pemilik` / `staf`. Staf boleh mengelola pesanan & stok; **tidak**
  boleh Pengaturan, ganti info rekening, atau mengelola akun.
- Halaman admin → Pengaturan → Akun: tambah/nonaktifkan staf, reset password.
- Cek peran di middleware `authed` per route, bukan hanya menyembunyikan menu.

**Selesai bila:** staf yang membuka `/admin/settings` langsung mendapat 403.

---

## Nanti

### 12. Coba warna lipstik (kamera)
**Tujuan:** pembeli mencoba warna lipstik di wajahnya lewat kamera HP.

- MediaPipe Face Landmarker (WASM + model), **disimpan di situs sendiri** dan dimuat hanya
  saat tombol ditekan (±5–8 MB, lalu masuk cache).
- Diproses di HP; foto/video tidak pernah dikirim ke server.
- Kolom `product_variants.color_hex` + isian warna di admin; tombol hanya muncul untuk
  produk kategori makeup yang punya `color_hex`.
- Gambar warna di area bibir (landmark bibir) pada `<canvas>`; ganti varian = ganti warna.
- Fallback yang jelas bila izin kamera ditolak atau HP terlalu lambat.

**Selesai bila:** berjalan lancar di Android kelas bawah; menolak izin kamera tidak memunculkan
error.

---

## Utang teknis kecil

- [ ] **`.gitattributes`** (`* text=auto eol=lf`) supaya peringatan LF/CRLF di Windows hilang.
- [ ] **Origin wajib di POST `/admin/login`** (saat ini boleh kosong); temuan kecil dari
      review keamanan.
- [ ] **Filter & pencarian di server** bila produk lebih dari ±300. Sekarang semua produk dikirim
      sekali, lalu disaring di browser (`ProductService.getFiltered`).
- [ ] **Gambar responsif** (`srcset` thumbnail/besar) di kartu produk, supaya HP tidak
      mengunduh 1200px.
- [ ] **Hapus file foto yatim** di `data/uploads/` (tidak dirujuk produk mana pun) lewat
      `runJobs` mingguan.
