-- Titik lokasi rumah pembeli untuk pesanan yang dikirim:
--   ''            cukup alamat tertulis (juga semua pesanan lama)
--   'wa'          pembeli akan mengirim lokasi lewat chat WhatsApp
--   '-5.1,105.2'  lintang,bujur dari GPS HP pembeli
ALTER TABLE orders ADD COLUMN location TEXT NOT NULL DEFAULT '';
