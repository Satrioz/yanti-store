# 🕌 Yanti Store

**Toko online fashion muslim & kosmetik halal untuk warga Desa Sidorejo, Lampung Timur, dan sekitarnya.**

Pilih produk di HP, lalu pesan lewat WhatsApp. Tidak perlu daftar akun, tidak perlu
instal aplikasi, dan bisa bayar di tempat (COD).

> **Status: Beta (v0.2)** — sudah bisa dipakai, masih terus disempurnakan.

<table>
  <tr>
    <td align="center"><img src="docs/screenshots/beranda.png" width="180" alt="Beranda toko" /><br /><sub>Beranda</sub></td>
    <td align="center"><img src="docs/screenshots/produk.png" width="180" alt="Detail produk dengan pilihan warna dan ukuran" /><br /><sub>Pilih warna & ukuran</sub></td>
    <td align="center"><img src="docs/screenshots/pesan.png" width="180" alt="Form pesanan" /><br /><sub>Pesan lewat WhatsApp</sub></td>
    <td align="center"><img src="docs/screenshots/admin.png" width="180" alt="Panel admin pemilik toko" /><br /><sub>Panel pemilik toko</sub></td>
  </tr>
</table>

---

## 🛍️ Cara belanja

1. **Buka toko** di browser HP.
2. **Pilih produk**, lalu pilih warna dan ukuran. Stok tiap varian langsung terlihat.
3. **Masukkan ke keranjang**, centang yang mau dipesan, lalu tekan **Lanjut Pesan**.
4. **Isi nama & nomor WhatsApp**, pilih cara terima barang dan cara bayar. Bila dikirim,
   titik lokasi Google Maps bisa ikut disertakan supaya kurir tidak nyasar.
5. Tekan **Pesan via WhatsApp**. Pesanan Anda terkirim ke WA toko, dan admin akan
   membalas dengan rincian dan cara bayarnya.

| Cara terima barang | Ongkir |
|---|---|
| 🏪 Ambil di toko | Tidak ada |
| 🛵 Diantar ke rumah (sekitar toko) | Sesuai zona, tampil sebelum pesan |
| 📦 Luar daerah | Dikonfirmasi lewat WA |

| Cara bayar | Keterangan |
|---|---|
| 💵 Bayar di tempat (COD) | Untuk ambil di toko & diantar |
| 🏦 Transfer / QRIS | Info rekening tampil setelah pesan; luar daerah menunggu ongkir dulu |

---

## ✨ Yang bisa dilakukan pembeli

- 🔎 **Cari & saring produk**: Fashion atau Kosmetik, kategori, brand (Rabbani, Nibras, Wardah, dan lainnya), dan harga.
- 👗 **Lihat stok per warna & ukuran**: varian yang habis dicoret, jadi tidak salah pesan.
- 🛒 **Keranjang tersimpan di HP**: tidak hilang walau browser ditutup.
- ❤️ **Wishlist**: simpan produk incaran. Tekan **Simpan ke WhatsApp** supaya daftarnya bisa
  dibuka lagi di HP lain, atau dibagikan ke keluarga.
- 🔗 **Bagikan produk ke grup WA**: link-nya tampil lengkap dengan foto, nama, dan harga.
- 📱 **Pasang di layar HP** seperti aplikasi, dan tetap bisa dibuka saat sinyal hilang.

## 🧑‍💼 Yang bisa dilakukan pemilik toko

Semua dari HP, lewat panel admin:

- 📊 **Ringkasan**: omzet bulan ini, grafik 6 bulan, produk terlaris, stok yang menipis.
- 🧾 **Pesanan**: kirim rincian dan tagihan ke WhatsApp pelanggan, konfirmasi setelah uang
  masuk, lalu tandai dikirim dan selesai. Isi chat mengikuti tahap pesanan; bila batal, alasannya ikut ditulis.
  Cari lewat nama, nomor WA, nomor pesanan, atau produk; saring menurut waktu, bayar, dan kirim.
- 📁 **Riwayat per bulan**: lihat omzet tiap bulan dan unduh pesanannya sebagai CSV untuk Excel.
  Pesanan percobaan bisa dihapus semua dari Pengaturan (database dicadangkan dulu).
  Pesanan yang tidak dikonfirmasi dalam 24 jam **batal otomatis** dan stoknya kembali.
- 👗 **Produk**: tambah dan ubah produk, unggah foto, atur stok tiap warna & ukuran.
- 🏷️ **Brand & Kategori**: brand baru cukup diketik saat menambah produk. Nama, warna label,
  dan kategori bisa dirapikan di satu halaman.
- ⚙️ **Pengaturan**: nomor WA toko, alamat, jam buka, Google Maps, info rekening, zona ongkir.

## 🔒 Privasi & keamanan

- Pembeli **tidak perlu membuat akun**. Data yang diminta hanya nama, nomor WA, dan alamat
  (bila diantar), dan hanya bisa dilihat pemilik toko. Titik lokasi hanya diambil kalau
  pembeli memilihnya sendiri.
- Data lokasi (GPS) di foto produk otomatis dihapus saat diunggah.
- Panel admin dilindungi password, dan data toko di-backup otomatis setiap hari.

---

## 🗺️ Rencana berikutnya

- 🔔 Notifikasi pesanan baru ke HP pemilik toko
- 🖼️ Beberapa foto per produk
- 🏷️ Harga coret untuk promo
- 💳 Pembayaran online (QRIS otomatis)
- 🚚 Lacak pengiriman
- 💄 Coba warna lipstik di wajah lewat kamera HP

---

## 👩‍💻 Untuk developer

Cara menjalankan, struktur kode, dan aturan kontribusi ada di
**[docs/DEVELOPER.md](docs/DEVELOPER.md)**, dan rencana pekerjaannya di
**[docs/ROADMAP.md](docs/ROADMAP.md)**.
Panduan menaruh toko online ada di **[deploy/DEPLOY.md](deploy/DEPLOY.md)**.

---

*Dibuat dengan ❤️ untuk Yanti Store, Lampung*
