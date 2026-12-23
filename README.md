# Yanti Store v 0.2

> **⚠️ Status: Beta** — Aplikasi ini masih dalam tahap pengembangan aktif (lihat roadmap di bawah).

Yanti Store adalah aplikasi toko online fashion muslim dan kosmetik untuk menunjang kebutuhan belanja online masyarakat desa Sidorejo Lampung Timur.

---

## ✨ Fitur

### Toko (untuk pelanggan)
- 🏠 **Beranda & halaman toko** — Tab Fashion / Kosmetik / Semua, filter kategori, brand, harga, urutan, tampilan grid/list
- 👗 **Varian asli** — Warna & ukuran per produk, stok per varian; varian habis dicoret
- 🖼️ **Foto produk** — Dikompres otomatis, dimuat bertahap (lazy)
- 🛍️ **Keranjang** — Tersimpan di HP, ikut harga & stok terbaru, tidak bisa melebihi stok
- 🚚 **Pengiriman** — Ambil di toko, diantar per zona (ongkir tetap), atau luar daerah (ongkir via WA)
- 💳 **Pembayaran** — COD atau transfer/QRIS (info rekening tampil setelah pesan)
- 📲 **Pesan via WhatsApp** — Pesanan tersimpan di server, lalu detailnya dikirim ke WA toko
- 🔗 **Link produk** — `/produk/12` bisa dibagikan ke grup WA dengan foto, nama & harga
- 📱 **PWA** — Bisa dipasang di layar HP dan tetap terbuka saat sinyal hilang
- ❤️ **Wishlist**, 🔔 toast, ⬆️ back to top

### Panel admin (`/admin/`, untuk pemilik toko)
- 📊 **Ringkasan** — Omzet bulan ini, grafik 6 bulan, produk terlaris, stok menipis
- 🧾 **Pesanan** — Status *menunggu → dikonfirmasi → dikirim → selesai / batal*, tombol chat pelanggan.
  Pesanan yang tidak dikonfirmasi dalam 24 jam **batal otomatis** dan stoknya kembali.
- 👗 **Produk** — Tambah/edit, unggah foto, varian & stok (termasuk pembuat varian massal), arsipkan
- ⚙️ **Pengaturan** — Nomor WA toko, alamat, jam buka, Google Maps, info transfer, zona ongkir, ganti password
- Dibuat mobile-first: nyaman dipakai dari HP

### Keamanan
- Login admin dengan bcrypt, sesi cookie HttpOnly, token CSRF, batas percobaan login
- Semua teks di-escape (XSS), batas ukuran request, batas 10 pesanan/jam per perangkat
- Backup database otomatis setiap hari (14 hari terakhir)

---

## ▶️ Menjalankan

Cukup **Go 1.22+**. Tidak perlu install database: SQLite sudah tertanam di program.

```bash
cd backend
ADMIN_PASSWORD=rahasia123 go run ./cmd/server
```

- Toko: http://localhost:8080
- Admin: http://localhost:8080/admin/ (username `admin`)

`ADMIN_PASSWORD` hanya dipakai saat database belum punya akun admin. Database,
foto, dan backup tersimpan di `backend/data/` (tidak ikut ke git).

```bash
go test ./...                              # jalankan tes
go run ./cmd/server passwd admin baru123   # reset password admin
go run ./cmd/server backup salinan.db      # backup manual
```

> Di PowerShell: `$env:ADMIN_PASSWORD="rahasia123"; go run ./cmd/server`

### Variabel lingkungan (semuanya opsional)

| Variabel | Default | Keterangan |
|---|---|---|
| `PORT` | `8080` | Port server |
| `DATA_DIR` | `data` | Folder database, foto, dan backup |
| `FRONTEND_DIR` | `../frontend` | Folder file toko |
| `PUBLIC_URL` | *(kosong)* | Alamat publik, mis. `https://yantistore.com`. Dipakai untuk preview link & cookie aman |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | `admin` / *(kosong)* | Membuat akun admin pertama |
| `TRUST_PROXY` | *(kosong)* | Isi `1` bila di belakang Caddy/Nginx/Fly.io |
| `ALLOWED_ORIGIN` | *(kosong)* | Hanya bila toko disajikan dari domain lain |
| `BACKUP_KEEP` | `14` | Jumlah backup harian yang disimpan |

Panduan menaruh toko online (VPS + HTTPS, atau Docker): [deploy/DEPLOY.md](deploy/DEPLOY.md).

---

## 🛠️ Tech Stack

| Layer | Teknologi |
|---|---|
| Toko | HTML, CSS, Vanilla JavaScript (tanpa framework/build step), PWA |
| Admin | Go `html/template` + form biasa (tanpa JS framework) |
| Backend | Go `net/http` |
| Database | SQLite (`modernc.org/sqlite`, murni Go tanpa CGO) |
| Order | WhatsApp deep-link |

---

## 📁 Struktur Project

```
yanti-store/
├── backend/
│   ├── cmd/server/main.go        ← Entry point, perintah passwd/backup, tugas latar
│   └── internal/
│       ├── config/               ← Konfigurasi dari environment
│       ├── db/                   ← Buka SQLite + migrasi (migrations/*.sql)
│       ├── domain/               ← Product, Variant, Order, status, error
│       ├── repository/           ← Akses data SQLite + seed produk awal
│       ├── service/              ← Logika bisnis (pesanan, stok, login, foto)
│       ├── handler/              ← API JSON, file toko, /produk/{id}, middleware
│       └── admin/                ← Panel admin (templates/, static/)
├── frontend/
│   ├── index.html, shop.html
│   ├── manifest.webmanifest, sw.js   ← PWA
│   ├── assets/ (css, icons)
│   └── src/ (config, models, services, ui, common.js, app.js, shop.js)
├── deploy/                       ← Caddyfile, systemd unit, DEPLOY.md
└── Dockerfile
```

---

## 🗺️ Roadmap

### ✅ v0.2 — Toko bisa dioperasikan pemilik
- [x] Database SQLite + migrasi
- [x] Panel admin: produk, foto, varian & stok, pesanan, pengaturan
- [x] Status pesanan + batal otomatis 24 jam
- [x] Ongkir per zona, COD / transfer
- [x] Dashboard statistik penjualan
- [x] Link produk dengan preview WhatsApp
- [x] PWA
- [x] Backup otomatis harian

### v0.3 — Berikutnya
- [ ] Notifikasi pesanan baru ke pemilik (mis. WA Business API / Telegram bot)
- [ ] Beberapa foto per produk
- [ ] Harga coret untuk promo
- [ ] Payment gateway (Midtrans / QRIS dinamis) bila transfer manual mulai merepotkan
- [ ] Tracking pengiriman
- [ ] Coba warna lipstik di wajah lewat kamera HP (MediaPipe, diproses di HP, tanpa upload foto). Butuh kode warna per varian di admin.

---

*Dibuat dengan ❤️ untuk Yanti Store, Lampung*
