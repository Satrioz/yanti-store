# Panduan Developer — Yanti Store

Dokumen ini untuk orang yang menjalankan, mengubah, atau men-deploy kode Yanti Store.
Gambaran umum untuk pengunjung ada di [README.md](../README.md).
Daftar pekerjaan berikutnya ada di [ROADMAP.md](ROADMAP.md).

- [Menjalankan di komputer](#menjalankan-di-komputer)
- [Konfigurasi](#konfigurasi)
- [Tech stack](#tech-stack)
- [Project structure](#project-structure)
- [Architecture & rules](#architecture--rules)
- [Testing](#testing)
- [Deploy](#deploy)
- [Git workflow](#git-workflow)

---

## Menjalankan di komputer

Cukup **Go 1.22+**. Tidak perlu install database: SQLite (`modernc.org/sqlite`, murni Go)
sudah tertanam di program. Tidak ada build step untuk frontend.

```bash
cd backend
ADMIN_PASSWORD=rahasia123 go run ./cmd/server
```

PowerShell:

```powershell
cd backend
$env:ADMIN_PASSWORD="rahasia123"; go run ./cmd/server
```

- Toko: http://localhost:8080
- Admin: http://localhost:8080/admin/ (username `admin`)

`ADMIN_PASSWORD` hanya dipakai saat database **belum punya akun admin**. Saat pertama kali
jalan, database diisi 32 produk contoh, 3 zona ongkir, dan pengaturan toko awal.

Database, foto unggahan, dan backup tersimpan di `backend/data/` (ada di `.gitignore`).
Hapus folder itu untuk mulai dari data contoh lagi.

### Perintah lain

```bash
go run ./cmd/server passwd admin passwordBaru   # reset password admin (semua sesi keluar)
go run ./cmd/server backup salinan.db           # backup manual (VACUUM INTO)
```

---

## Konfigurasi

Semua lewat environment variable, dan semuanya opsional.

| Variabel | Default | Keterangan |
|---|---|---|
| `PORT` | `8080` | Port server |
| `DATA_DIR` | `data` | Folder database, foto, dan backup |
| `FRONTEND_DIR` | `../frontend` | Folder file toko |
| `PUBLIC_URL` | *(kosong)* | Alamat publik, mis. `https://yantistore.com`. Dipakai untuk link preview (OG) dan mengaktifkan cookie `Secure` bila https. **Wajib diisi di production.** |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | `admin` / *(kosong)* | Membuat akun admin pertama |
| `TRUST_PROXY` | *(kosong)* | Isi `1` bila di belakang Caddy/Nginx/Fly.io, supaya IP asli dibaca dari `X-Forwarded-For` (entri paling kanan) |
| `ALLOWED_ORIGIN` | *(kosong)* | CORS untuk `/api`, hanya bila toko disajikan dari domain lain |
| `BACKUP_KEEP` | `14` | Jumlah backup harian yang disimpan |

Nomor WA toko, alamat, jam buka, link Maps, info rekening, dan zona ongkir **tidak** diatur
lewat env, melainkan di panel admin → **Pengaturan** (tersimpan di tabel `settings`).

---

## Tech stack

| Bagian | Teknologi |
|---|---|
| Toko | HTML, CSS, Vanilla JavaScript: tanpa framework dan tanpa build step. PWA (manifest + service worker). |
| Admin | Go `html/template` + form HTML biasa, sedikit JS untuk kenyamanan (semua halaman tetap jalan tanpa JS) |
| Backend | Go stdlib `net/http` (routing Go 1.22: `GET /x/{id}`) |
| Database | SQLite, mode WAL, migration `.sql` yang di-embed |
| Dependency | `modernc.org/sqlite`, `golang.org/x/crypto/bcrypt`, `golang.org/x/image` |
| Font | DM Sans & Playfair Display, disimpan di `frontend/assets/fonts/` (SIL OFL) |

---

## Project structure

```
yanti-store/
├── backend/
│   ├── cmd/server/main.go        ← entry point, command passwd/backup, background job
│   └── internal/
│       ├── config/               ← konfigurasi dari environment
│       ├── db/                   ← buka SQLite + migration (migrations/*.sql)
│       ├── domain/               ← Product, Variant, Order, status, error, format Rupiah
│       ├── repository/           ← query SQL + seed produk awal
│       ├── service/              ← business logic: pesanan, stok, login, foto, pengaturan
│       ├── handler/              ← API JSON, file toko, /produk/{id}, middleware
│       └── admin/                ← panel admin (templates/, static/ di-embed)
├── frontend/
│   ├── index.html, shop.html
│   ├── manifest.webmanifest, sw.js   ← PWA
│   ├── assets/ (css, fonts, icons)
│   └── src/
│       ├── config/, constants/, models/
│       ├── services/             ← product, cart, wishlist, order, store (data & localStorage)
│       ├── ui/components/        ← fungsi yang mengembalikan HTML string
│       ├── ui/views/             ← menghubungkan service ↔ DOM
│       ├── common.js             ← boot bersama, esc(), apiFetch()
│       └── app.js, shop.js       ← entry per halaman
├── deploy/                       ← Caddyfile, systemd unit, DEPLOY.md
├── docs/                         ← dokumen ini + screenshot README
└── Dockerfile
```

### Endpoint

| Method & path | Untuk |
|---|---|
| `GET /api/v1/products`, `GET /api/v1/products/{id}` | Katalog (produk yang diarsipkan tidak tampil) |
| `GET /api/v1/store` | Info toko, zona ongkir, brand & kategori yang tampil |
| `POST /api/v1/orders` | Buat pesanan (maks. 30 pesanan berhasil/jam per IP, body maks. 64 KiB) |
| `GET /produk/{id}` | Halaman toko dengan tag OG untuk preview WhatsApp |
| `GET /uploads/...` | Foto produk (cache immutable) |
| `/admin/...` | Panel admin (butuh login) |
| `GET /healthz` | Health check |

Tidak ada endpoint publik untuk membaca pesanan; pesanan hanya terlihat di admin.

---

## Architecture & rules

### Backend

- **Layered architecture:** `handler` → `service` → `repository`. Validasi dan business logic ada di
  `service`; `repository` hanya SQL.
- **Domain error:** pakai `domain.NewError(domain.ErrInvalidInput, "...")` (atau
  `ErrNotFound` / `ErrInsufficientStock`). Handler memetakannya ke 400/404/409; error lain
  menjadi 500 tanpa membocorkan detail.
- **Single connection SQLite** (`SetMaxOpenConns(1)`): jangan menjalankan query lain selagi
  `rows` masih terbuka. Tutup dulu `rows`, baru query berikutnya.
- **Migration:** tambah file baru `internal/db/migrations/000N_nama.sql`. Jangan mengubah
  migration yang sudah ada; yang sudah dijalankan dicatat di tabel `schema_migrations`.
- **Stok per varian** (warna × ukuran). Saat pesanan dibuat, stok di-reserve secara atomic dalam
  satu transaksi (`UPDATE ... WHERE stock >= ?`), jadi tidak bisa oversell. Stok kembali
  saat pesanan dibatalkan.
- **Status pesanan:** `menunggu → dikonfirmasi → dikirim → selesai`, dan `batal` dari
  menunggu/dikonfirmasi. Transisi diatur di `domain/order.go`.
- **Tombol "& kabari"** (`data-chat`, `submitThenChat` di `admin.js`): menyimpan status, lalu
  membuka chat dari `#chat-link` di halaman berikutnya. Tanpa JS, tombolnya hanya mengubah status.
- **Chat admin ke pelanggan** disusun di `admin/messages.go` menurut status, cara bayar, dan
  cara kirim. Jangan pakai emoji di pesan WhatsApp: rusak di WhatsApp Desktop lewat link `wa.me`.
- **Pengiriman & pembayaran tidak punya default value:** pembeli harus memilih, dan server
  menolak pesanan yang kosong. `orders.location` berisi `""` (alamat tertulis saja), `"wa"`
  (dikirim lewat chat), atau `"lat,lng"` dari GPS. Pesanan ambil di toko tidak menyimpan lokasi.
  GPS browser hanya jalan di HTTPS (atau `localhost`).
- **Brand & kategori** ada di tabel `brands` dan `categories` (migration `0002`); produk
  menyimpan slug-nya. Brand diketik bebas di form produk: `CatalogService.ResolveBrand`
  mencocokkan nama atau slug tanpa peduli huruf besar/kecil, dan membuat brand baru bila
  belum ada (warna diambil dari palet `domain.BrandColors`). Brand tidak punya jenis; ia
  tampil di tab Fashion/Kosmetik sesuai produknya. Kategori terikat satu jenis dan jenisnya
  tidak bisa diubah. Kategori yang masih dipakai produk
  tidak bisa dihapus; brand bisa, dengan memindahkan produknya ke brand lain (`move_to`).
  Slug `semua` dan `promo` dicadangkan untuk filter toko.
- **Background job** (`runJobs` di `main.go`): setiap 10 menit membatalkan pesanan `menunggu`
  yang lebih dari 36 jam (batas bayar di tagihan 24 jam); sekali sehari backup ke `data/backups/`.
- **Admin:** password bcrypt; session token disimpan sebagai hash SHA-256, berlaku 7 hari;
  CSRF token per session di setiap form POST; Origin check; login diblokir 15 menit
  setelah 5 kali gagal. Semua halaman admin dikirim dengan `Cache-Control: no-store`.
- **Foto:** di-decode, diputar sesuai EXIF, diperkecil ke 1200px + thumbnail 400px, lalu
  disimpan ulang sebagai JPEG. Penyimpanan ulang ini juga membuang EXIF/GPS dan memastikan
  file selain gambar tidak pernah tersaji.

### Frontend

- **Selalu escape data dari server** dengan `esc()` sebelum dimasukkan ke HTML string.
  Jangan menaruh data di atribut `onclick`; simpan di `data-*` lalu baca dari JS.
- **Module** memakai pola IIFE dengan variabel global (`CartService`, `ProductModalView`,
  ...). Urutan `<script>` di `index.html` / `shop.html` penting.
- **Local storage** (`localStorage`): keranjang `yanti_cart_v2`, wishlist `yanti_wishlist`,
  info toko `yanti_store_info`. Bila format datanya berubah, ganti nama key-nya.
- **Brand & kategori** datang dari `/api/v1/store` (lihat `Catalog` di
  `app.constants.js`). Filter hanya menampilkan brand/kategori yang punya produk di tab itu;
  nama brand di beranda (`[data-brands]`) diisi oleh `HeroView`. Jangan menulis nama brand
  langsung di HTML/JS.
- **Filter harga** dihitung dari harga produk di tab yang aktif (`priceRangeFor` di
  `app.constants.js`), jadi tidak ada batas yang perlu diubah saat ada produk lebih mahal.
  `priceMin` / `priceMax` bernilai `null` berarti tanpa batas.
- **Wishlist lewat link:** `shop.html?wishlist=3,7,12` menambahkan produk itu ke wishlist
  pengunjung, lalu parameter dihapus dari URL.
- **Offline notice:** `_watchConnection()` di `common.js` mengecek `HEAD /healthz` (tidak lewat
  service worker) dan menampilkan bar di atas halaman bila server tidak menjawab.
- **Service worker** (`sw.js`): network-first untuk halaman, CSS, JS, dan API;
  cache-first untuk `/uploads/`; `/admin` tidak pernah di-cache.
  **Naikkan `VERSION`** setiap kali daftar `SHELL` berubah.
- **Warna:** `--accent` untuk dekorasi, `--accent-strong` untuk teks dan tombol berteks
  putih (kontras ≥ 4.5:1). Touch target tombol minimal 44×44 px.
- **WhatsApp:** tab WA dibuka *sebelum* `fetch` pesanan, karena browser memblokir
  `window.open()` yang dipanggil setelah `await`.

---

## Testing

```bash
cd backend
gofmt -l .        # harus kosong
go vet ./...
go test ./...
```

Tes mencakup: total & ongkir, stock reservation (termasuk pesanan bersamaan), pembatalan &
pengembalian stok, auto-cancel, validasi pesanan & produk, login/lockout/ganti password,
CSRF & session admin, unggah foto (resize, rotasi EXIF), tag OG, file tersembunyi, rate limit.

Frontend belum punya tes otomatis. Sebelum merge, cek manual di layar HP (±375px) dan
desktop:

- [ ] Halaman toko: filter (tombol **Filter** di HP), pencarian, empty state.
- [ ] Detail produk → pilih varian → keranjang → form pesan → WhatsApp terbuka.
- [ ] Form pesan kosong menampilkan error di bawah kolomnya.
- [ ] Wishlist → **Simpan ke WhatsApp** → link dibuka di browser lain.
- [ ] Admin: konfirmasi pesanan, ubah stok, unggah foto, lalu cek hasilnya di toko.
- [ ] Console browser bebas error.

---

## Deploy

Panduan lengkap (VPS + Caddy dengan HTTPS otomatis, atau Docker) ada di
[deploy/DEPLOY.md](../deploy/DEPLOY.md). Singkatnya:

- Build: `CGO_ENABLED=0 go build ./cmd/server` menghasilkan satu file binary tanpa
  dependency C.
- Isi `PUBLIC_URL`, `TRUST_PROXY=1` (bila di belakang proxy), dan `ADMIN_PASSWORD` untuk
  jalan pertama.
- Folder `DATA_DIR` harus persistent (volume), karena di sanalah database dan foto berada.
- Setelah online: isi nomor WA, alamat, dan info rekening di admin → Pengaturan.

---

## Git workflow

- `main` selalu dalam kondisi bisa di-deploy.
- Buat branch per pekerjaan (`feat/...`, `fix/...`), lalu buka pull request ke `main`.
- Sebelum PR: `gofmt`, `go vet`, `go test` hijau, dan checklist manual di atas sudah dicek. Tiga yang pertama
  juga dicek otomatis oleh CI (`.github/workflows/ci.yml`).
- Jangan commit isi `backend/data/` atau file `.db`: di dalamnya ada data pelanggan.
