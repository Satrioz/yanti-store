-- Brand & kategori dikelola dari panel admin (sebelumnya tertulis di kode).
-- products.brand / products.category tetap menyimpan slug, jadi produk lama
-- tidak perlu diubah. Slug tidak pernah berubah; yang bisa diubah hanya nama.

CREATE TABLE brands (
    id         INTEGER PRIMARY KEY,
    slug       TEXT    NOT NULL UNIQUE,
    name       TEXT    NOT NULL,
    name_key   TEXT    NOT NULL UNIQUE, -- nama huruf kecil, untuk cegah dobel
    color      TEXT    NOT NULL,
    active     INTEGER NOT NULL DEFAULT 1,
    created_at INTEGER NOT NULL
);

CREATE TABLE categories (
    id         INTEGER PRIMARY KEY,
    slug       TEXT    NOT NULL UNIQUE,
    name       TEXT    NOT NULL,
    name_key   TEXT    NOT NULL,
    emoji      TEXT    NOT NULL DEFAULT '',
    type       TEXT    NOT NULL CHECK (type IN ('fashion', 'beauty')),
    sort_order INTEGER NOT NULL DEFAULT 0,
    active     INTEGER NOT NULL DEFAULT 1,
    created_at INTEGER NOT NULL,
    UNIQUE (type, name_key)
);

INSERT INTO brands (slug, name, name_key, color, created_at) VALUES
    ('rabbani', 'Rabbani', 'rabbani', '#1a5276', strftime('%s', 'now')),
    ('nibras',  'Nibras',  'nibras',  '#6c3483', strftime('%s', 'now')),
    ('wardah',  'Wardah',  'wardah',  '#1a7a4a', strftime('%s', 'now')),
    ('lainnya', 'Lainnya', 'lainnya', '#7a5c7e', strftime('%s', 'now'));

INSERT INTO categories (slug, name, name_key, emoji, type, sort_order, created_at) VALUES
    ('wanita',    'Wanita',    'wanita',    '🧕', 'fashion', 10, strftime('%s', 'now')),
    ('pria',      'Pria',      'pria',      '👘', 'fashion', 20, strftime('%s', 'now')),
    ('anak',      'Anak-anak', 'anak-anak', '👦', 'fashion', 30, strftime('%s', 'now')),
    ('makeup',    'Makeup',    'makeup',    '💄', 'beauty',  10, strftime('%s', 'now')),
    ('skincare',  'Skincare',  'skincare',  '🧴', 'beauty',  20, strftime('%s', 'now')),
    ('perawatan', 'Perawatan', 'perawatan', '✨', 'beauty',  30, strftime('%s', 'now'));
