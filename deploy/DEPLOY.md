# Menaruh Yanti Store online

Aplikasi ini satu program Go yang menyajikan toko, API, dan panel admin
sekaligus. Datanya (database SQLite, foto produk, backup) ada di satu
folder `data/`.

Ada dua cara yang disarankan. Pilih salah satu.

---

## Pilihan A — VPS murah + Caddy (paling hemat)

Cocok untuk VPS 1 vCPU / 1 GB RAM (±Rp50–80 rb/bulan, mis. IDCloudHost,
Biznet Gio, DigitalOcean). Contoh di bawah untuk Ubuntu 24.04.

### 1. Siapkan domain
Beli domain (mis. `yantistore.com`), lalu buat **A record** yang mengarah
ke IP VPS. Tunggu beberapa menit sampai aktif.

### 2. Build di komputer sendiri
```bash
cd backend
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o server ./cmd/server
```

### 3. Salin ke server
```bash
ssh root@IP_VPS "useradd -r -s /usr/sbin/nologin yanti; mkdir -p /opt/yanti-store/data"
scp backend/server root@IP_VPS:/opt/yanti-store/
scp -r frontend root@IP_VPS:/opt/yanti-store/
ssh root@IP_VPS "chown -R yanti /opt/yanti-store/data"
```

### 4. Jalankan sebagai service
Edit `deploy/yanti-store.service`: ganti domain di `PUBLIC_URL`, lalu buka
komentar `ADMIN_PASSWORD` dan isi dengan password yang kuat.
```bash
scp deploy/yanti-store.service root@IP_VPS:/etc/systemd/system/
ssh root@IP_VPS "systemctl daemon-reload && systemctl enable --now yanti-store"
```
Setelah login admin pertama berhasil, **hapus lagi baris `ADMIN_PASSWORD`**
dari file service lalu `systemctl daemon-reload && systemctl restart yanti-store`.

### 5. HTTPS dengan Caddy
```bash
ssh root@IP_VPS "apt install -y caddy"
# ganti domain di deploy/Caddyfile dulu
scp deploy/Caddyfile root@IP_VPS:/etc/caddy/Caddyfile
ssh root@IP_VPS "systemctl reload caddy"
```
Caddy otomatis membuat sertifikat HTTPS. Buka `https://yantistore.com`.

### Update aplikasi
Ulangi langkah 2–3, lalu `ssh root@IP_VPS "systemctl restart yanti-store"`.
Folder `data/` tidak tersentuh.

---

## Pilihan B — Docker (Fly.io, Railway, atau VPS dengan Docker)

```bash
docker build -t yanti-store .
docker run -d --name yanti --restart unless-stopped \
  -p 8080:8080 -v yanti-data:/data \
  -e PUBLIC_URL=https://yantistore.com -e TRUST_PROXY=1 \
  -e ADMIN_PASSWORD=ganti-dengan-password-kuat \
  yanti-store
```
Di layanan seperti Fly.io/Railway, **wajib pasang volume** ke `/data`,
kalau tidak, database hilang setiap deploy.

---

## Setelah online: cek daftar ini

- [ ] Login ke `https://domainmu/admin/` dan **ganti password** di Pengaturan.
- [ ] Isi **nomor WhatsApp toko**, alamat, jam buka, link Google Maps, dan
      info transfer di menu **Pengaturan**.
- [ ] Atur **zona pengiriman** dan ongkirnya.
- [ ] Ganti stok & foto produk di menu **Produk** (data awal hanya contoh).
- [ ] Coba pesan satu produk dari HP sendiri sampai chat WA masuk.
- [ ] Bagikan satu link produk ke WhatsApp, pastikan muncul foto & harga.

## Backup

- Server otomatis membuat backup harian di `data/backups/` (14 hari terakhir).
- Backup itu masih di server yang sama. **Salin ke tempat lain** secara
  berkala, mis. dari komputer sendiri:
  ```bash
  scp -r root@IP_VPS:/opt/yanti-store/data/backups ./backup-yanti
  ```
- Backup manual kapan saja (aman walau server jalan):
  `./server backup /tmp/yanti-sekarang.db`

## Lupa password admin
```bash
ssh root@IP_VPS
cd /opt/yanti-store && sudo -u yanti DATA_DIR=data ./server passwd admin passwordBaru123
```
