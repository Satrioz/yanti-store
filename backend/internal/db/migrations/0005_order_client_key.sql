-- Kode acak dari browser pembeli. Pesanan yang terkirim ulang karena sinyal
-- lambat membawa kode yang sama, jadi tidak tersimpan dua kali ('' = tanpa kode).
ALTER TABLE orders ADD COLUMN client_key TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX idx_orders_client_key ON orders(client_key) WHERE client_key <> '';
