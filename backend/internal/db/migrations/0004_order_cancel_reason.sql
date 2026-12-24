-- Alasan pembatalan, disampaikan ke pelanggan lewat chat ('' = tidak dicatat).
ALTER TABLE orders ADD COLUMN cancel_reason TEXT NOT NULL DEFAULT '';
