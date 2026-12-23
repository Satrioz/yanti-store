const CartService = (() => {
  const KEY = AppConfig.CART_STORAGE_KEY;
  let _items = _load();
  let _onChange = null;

  // Keranjang versi lama (sebelum ada varian) tidak bisa dipakai lagi.
  try {
    localStorage.removeItem("yanti_cart");
  } catch {}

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
          Number.isInteger(i.variantId) &&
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

  // ── Stock (per varian) ──────────────────────────────────────────────────
  function qtyForVariant(variantId) {
    return _items.find((i) => i.variantId === variantId)?.qty ?? 0;
  }

  /** Berapa lagi varian ini boleh ditambahkan (stok dikurangi isi keranjang, maks. per produk). */
  function remainingFor(variantId) {
    const found = ProductService.getVariant(variantId);
    const stock = found ? found.variant.stock : 0;
    const inCart = qtyForVariant(variantId);
    return Math.max(0, Math.min(stock, AppConfig.MAX_QTY_PER_ITEM) - inCart);
  }

  /**
   * Menyamakan keranjang dengan data produk terbaru dari server:
   * buang varian yang sudah tidak ada/habis, perbarui harga/nama/foto, potong qty yang melebihi stok.
   * Mengembalikan true bila ada yang berubah.
   */
  function syncWithProducts() {
    let changed = false;
    _items = _items.filter((item) => {
      const found = ProductService.getVariant(item.variantId);
      if (!found || found.variant.stock === 0) {
        changed = true;
        return false;
      }
      const { product: p, variant: v } = found;
      const fresh = {
        id: p.id,
        price: p.price,
        name: p.name,
        emoji: p.emoji,
        thumb: p.thumb,
        color: v.color,
        size: v.size,
      };
      for (const k of Object.keys(fresh)) {
        if (item[k] !== fresh[k]) {
          item[k] = fresh[k];
          changed = true;
        }
      }
      const allowed = Math.min(AppConfig.MAX_QTY_PER_ITEM, v.stock);
      if (item.qty > allowed) {
        item.qty = allowed;
        changed = true;
      }
      return true;
    });
    if (changed) _commit();
    return changed;
  }

  // ── Mutations ───────────────────────────────────────────────────────────
  /** @returns {{ok: boolean, message?: string}} */
  function addItem(product, variant) {
    if (remainingFor(variant.id) <= 0) {
      const label = variantLabel(variant);
      return {
        ok: false,
        message: `⚠️ Stok ${product.name}${label ? ` (${label})` : ""} sudah semua di keranjang`,
      };
    }
    const existing = _items.find((i) => i.variantId === variant.id);
    if (existing) {
      existing.qty++;
    } else {
      _items.push(createCartItem(product, variant));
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
    if (delta > 0 && remainingFor(item.variantId) < delta) {
      return { ok: false, message: `⚠️ Stok ${item.name} tidak cukup` };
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
      items: _items.map((i) => ({
        ...i,
        canIncrease: remainingFor(i.variantId) > 0,
      })),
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
    qtyForVariant,
    remainingFor,
    syncWithProducts,
    getTotalCount,
    getTotalPrice,
    getSnapshot,
  });
})();
