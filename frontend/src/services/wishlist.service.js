const WishlistService = (() => {
  const KEY = AppConfig.WISHLIST_STORAGE_KEY;
  let _ids = _load();
  let _onChange = null;

  function _load() {
    try {
      const raw = JSON.parse(localStorage.getItem(KEY));
      return Array.isArray(raw) ? raw.filter(Number.isInteger) : [];
    } catch {
      return [];
    }
  }
  function _save() {
    try {
      localStorage.setItem(KEY, JSON.stringify(_ids));
    } catch {}
  }
  function _notify() {
    if (typeof _onChange === "function") _onChange(getSnapshot());
  }

  window.addEventListener("storage", (e) => {
    if (e.key !== KEY) return;
    _ids = _load();
    _notify();
  });

  function subscribe(cb) {
    _onChange = cb;
  }

  function toggle(id) {
    if (has(id)) {
      _ids = _ids.filter((x) => x !== id);
    } else {
      _ids.push(id);
    }
    _save();
    _notify();
  }

  function remove(id) {
    _ids = _ids.filter((x) => x !== id);
    _save();
    _notify();
  }

  /**
   * Tambahkan banyak produk sekaligus (dari link wishlist yang dibagikan).
   * Produk yang tidak ada / sudah tidak dijual dilewati.
   * @returns {{added: number, valid: number}}
   */
  function addMany(ids) {
    const valid = ids.filter((id) => ProductService.getById(id));
    const fresh = valid.filter((id) => !has(id));
    if (fresh.length) {
      _ids.push(...fresh);
      _save();
      _notify();
    }
    return { added: fresh.length, valid: valid.length };
  }

  /** Link yang memulihkan wishlist ini di HP mana pun. */
  function shareUrl() {
    const ids = getProducts().map((p) => p.id);
    return `${location.origin}/shop.html?wishlist=${ids.join(",")}`;
  }

  function has(id) {
    return _ids.includes(id);
  }
  function getCount() {
    return _ids.length;
  }
  function getProducts() {
    return _ids.map((id) => ProductService.getById(id)).filter(Boolean);
  }

  function getSnapshot() {
    return Object.freeze({
      ids: [..._ids],
      count: _ids.length,
      products: getProducts(),
    });
  }

  return Object.freeze({
    subscribe,
    toggle,
    remove,
    has,
    addMany,
    shareUrl,
    getCount,
    getProducts,
    getSnapshot,
  });
})();
