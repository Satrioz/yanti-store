CREATE TABLE products (
    id          INTEGER PRIMARY KEY,
    name        TEXT    NOT NULL,
    type        TEXT    NOT NULL,
    category    TEXT    NOT NULL,
    brand       TEXT    NOT NULL,
    price       INTEGER NOT NULL CHECK (price >= 0),
    emoji       TEXT    NOT NULL DEFAULT '',
    badge       TEXT    NOT NULL DEFAULT '',
    description TEXT    NOT NULL DEFAULT '',
    image       TEXT    NOT NULL DEFAULT '',
    thumb       TEXT    NOT NULL DEFAULT '',
    active      INTEGER NOT NULL DEFAULT 1,
    created_at  INTEGER NOT NULL,
    updated_at  INTEGER NOT NULL
);

CREATE TABLE product_variants (
    id         INTEGER PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    color      TEXT    NOT NULL DEFAULT '',
    size       TEXT    NOT NULL DEFAULT '',
    stock      INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    sort_order INTEGER NOT NULL DEFAULT 0,
    UNIQUE (product_id, color, size)
);
CREATE INDEX idx_variants_product ON product_variants (product_id);

CREATE TABLE shipping_zones (
    id   INTEGER PRIMARY KEY,
    name TEXT    NOT NULL,
    fee  INTEGER NOT NULL CHECK (fee >= 0)
);

CREATE TABLE orders (
    id              INTEGER PRIMARY KEY,
    customer_name   TEXT    NOT NULL,
    customer_phone  TEXT    NOT NULL,
    address         TEXT    NOT NULL,
    note            TEXT    NOT NULL DEFAULT '',
    delivery_method TEXT    NOT NULL,
    zone_name       TEXT    NOT NULL DEFAULT '',
    payment_method  TEXT    NOT NULL,
    subtotal        INTEGER NOT NULL,
    shipping_fee    INTEGER NOT NULL DEFAULT 0,
    total           INTEGER NOT NULL,
    status          TEXT    NOT NULL,
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL
);
CREATE INDEX idx_orders_status_created ON orders (status, created_at);

CREATE TABLE order_items (
    id         INTEGER PRIMARY KEY,
    order_id   INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products (id) ON DELETE SET NULL,
    variant_id INTEGER REFERENCES product_variants (id) ON DELETE SET NULL,
    name       TEXT    NOT NULL,
    emoji      TEXT    NOT NULL DEFAULT '',
    price      INTEGER NOT NULL,
    color      TEXT    NOT NULL DEFAULT '',
    size       TEXT    NOT NULL DEFAULT '',
    qty        INTEGER NOT NULL CHECK (qty > 0),
    subtotal   INTEGER NOT NULL
);
CREATE INDEX idx_order_items_order ON order_items (order_id);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE admins (
    id            INTEGER PRIMARY KEY,
    username      TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    created_at    INTEGER NOT NULL
);

CREATE TABLE sessions (
    token_hash TEXT    PRIMARY KEY,
    admin_id   INTEGER NOT NULL REFERENCES admins (id) ON DELETE CASCADE,
    csrf_token TEXT    NOT NULL,
    expires_at INTEGER NOT NULL
);
