const CartService = (() => {
  const KEY = AppConfig.CART_STORAGE_KEY;
  let _items = _load();
  let _onChange = null;

  // ── Persistence ─────────────────────────────────────────────────────────
  function _load() {
    try {
      const raw = JSON.parse(localStorage.getItem(KEY));
      if (!Array.isArray(raw)) return [];
      return raw.filter(
        (i) =>
          i &&
          typeof i.key === "string" &&
          Number.isInteger(i.id) &&
          Number.isInteger(i.qty) &&
          i.qty > 0,
      );
    } catch {
      return [];
    }
  }
  function _save() {
    try {
      localStorage.setItem(KEY, JSON.stringify(_items));
    } catch {}
  }

  // Keranjang di tab lain berubah → ikut diperbarui.
  window.addEventListener("storage", (e) => {
    if (e.key !== KEY) return;
    _items = _load();
    _notify();
  });

  function subscribe(cb) {
    _onChange = cb;
  }
  function _notify() {
    if (typeof _onChange === "function") _onChange(getSnapshot());
  }
  function _commit() {
    _save();
    _notify();
  }

  // ── Stock ───────────────────────────────────────────────────────────────
  /** Jumlah produk ini di keranjang, semua varian (warna/ukuran) dijumlahkan. */
  function qtyForProduct(productId) {
    return _items
      .filter((i) => i.id === productId)
      .reduce((s, i) => s + i.qty, 0);
  }

  /** Berapa lagi produk ini boleh ditambahkan (sisa stok dikurangi isi keranjang). */
  function remainingFor(productId) {
    const p = ProductService.getById(productId);
    const stock = p ? p.stock : 0;
    return Math.max(0, stock - qtyForProduct(productId));
  }

  /**
   * Menyamakan keranjang dengan data produk terbaru dari server:
   * buang produk yang sudah tidak ada, perbarui harga/nama, potong qty yang melebihi stok.
   * Mengembalikan true bila ada yang berubah.
   */
  function syncWithProducts() {
    let changed = false;
    const used = {};
    _items = _items.filter((item) => {
      const p = ProductService.getById(item.id);
      if (!p || p.stock === 0) {
        changed = true;
        return false;
      }
      if (
        item.price !== p.price ||
        item.name !== p.name ||
        item.emoji !== p.emoji
      ) {
        Object.assign(item, { price: p.price, name: p.name, emoji: p.emoji });
        changed = true;
      }
      const allowed = Math.min(
        AppConfig.MAX_QTY_PER_ITEM,
        p.stock - (used[p.id] || 0),
      );
      if (allowed <= 0) {
        changed = true;
        return false;
      }
      if (item.qty > allowed) {
        item.qty = allowed;
        changed = true;
      }
      used[p.id] = (used[p.id] || 0) + item.qty;
      return true;
    });
    if (changed) _commit();
    return changed;
  }

  // ── Mutations ───────────────────────────────────────────────────────────
  /** @returns {{ok: boolean, message?: string}} */
  function addItem(product, color, size) {
    if (remainingFor(product.id) <= 0) {
      return {
        ok: false,
        message: `⚠️ Stok ${product.name} sudah habis di keranjang`,
      };
    }
    const item = createCartItem(product, color, size);
    const existing = _items.find((i) => i.key === item.key);
    if (existing) {
      if (existing.qty >= AppConfig.MAX_QTY_PER_ITEM) {
        return {
          ok: false,
          message: `⚠️ Maksimal ${AppConfig.MAX_QTY_PER_ITEM} per produk`,
        };
      }
      existing.qty++;
    } else {
      _items.push(item);
    }
    _commit();
    return { ok: true };
  }

  function removeItem(key) {
    _items = _items.filter((i) => i.key !== key);
    _commit();
  }

  /** @returns {{ok: boolean, message?: string}} */
  function changeQty(key, delta) {
    const item = _items.find((i) => i.key === key);
    if (!item) return { ok: false };
    if (delta > 0) {
      if (remainingFor(item.id) < delta) {
        return { ok: false, message: `⚠️ Stok ${item.name} tidak cukup` };
      }
      if (item.qty + delta > AppConfig.MAX_QTY_PER_ITEM) {
        return {
          ok: false,
          message: `⚠️ Maksimal ${AppConfig.MAX_QTY_PER_ITEM} per produk`,
        };
      }
    }
    item.qty += delta;
    if (item.qty <= 0) removeItem(key);
    else _commit();
    return { ok: true };
  }

  function removeSelected(keys) {
    _items = _items.filter((i) => !keys.includes(i.key));
    _commit();
  }

  function clear() {
    _items = [];
    _commit();
  }

  function getTotalCount() {
    return _items.reduce((s, i) => s + i.qty, 0);
  }
  function getTotalPrice() {
    return _items.reduce((s, i) => s + i.price * i.qty, 0);
  }

  function getSnapshot() {
    return Object.freeze({
      items: _items.map((i) => ({ ...i, canIncrease: remainingFor(i.id) > 0 })),
      count: getTotalCount(),
      total: getTotalPrice(),
    });
  }

  return Object.freeze({
    subscribe,
    addItem,
    removeItem,
    changeQty,
    removeSelected,
    clear,
    qtyForProduct,
    remainingFor,
    syncWithProducts,
    getTotalCount,
    getTotalPrice,
    getSnapshot,
  });
})();
