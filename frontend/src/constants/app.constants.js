// Kategori & brand diatur pemilik di panel admin (Brand & Kategori) dan
// dikirim lewat /api/v1/store. Lihat Catalog di bawah.

const ALL_CATEGORIES = Object.freeze({ id: "semua", label: "Semua" });
const PROMO_CATEGORY = Object.freeze({ id: "promo", label: "🔥 Promo" });
const ALL_BRANDS = Object.freeze({
  id: "semua",
  label: "Semua brand",
  color: null,
});

// ── Sort ──────────────────────────────────────────────────────────────────────

const SORT_OPTIONS = Object.freeze([
  { id: "default", label: "Urutkan" },
  { id: "price-asc", label: "Termurah" },
  { id: "price-desc", label: "Termahal" },
  { id: "name-asc", label: "Nama A → Z" },
  { id: "name-desc", label: "Nama Z → A" },
]);

// ── Default filter state ──────────────────────────────────────────────────────

const DEFAULT_FILTER = Object.freeze({
  category: "semua",
  brand: "semua",
  type: "semua",
  sort: "default",
  query: "",
  priceMin: null, // null = tanpa batas, jadi produk semahal apa pun tetap tampil
  priceMax: null,
  view: "grid", // 'grid' | 'list'
});

/** Brand & kategori dari info toko, dalam bentuk pill { id, label, color }. */
const Catalog = (() => {
  // "zoya-cosmetics" → "Zoya Cosmetics", untuk brand yang tidak ada di daftar.
  const _title = (slug) =>
    String(slug || "")
      .split("-")
      .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
      .join(" ");

  function _list(key) {
    const list = StoreService.get()[key];
    return Array.isArray(list) ? list : [];
  }

  function brand(slug) {
    const b = _list("brands").find((x) => x.slug === slug);
    return b
      ? { id: b.slug, label: b.name, color: b.color }
      : { id: slug, label: _title(slug), color: null };
  }

  function category(slug) {
    if (slug === ALL_CATEGORIES.id) return ALL_CATEGORIES;
    if (slug === PROMO_CATEGORY.id) return PROMO_CATEGORY;
    const c = _list("categories").find((x) => x.slug === slug);
    if (!c) return { id: slug, label: _title(slug) };
    return { id: c.slug, label: c.emoji ? `${c.emoji} ${c.name}` : c.name };
  }

  /** Brand yang punya produk (di tab ini), "Lainnya" paling akhir. */
  function brands(products) {
    const used = new Set(products.map((p) => p.brand));
    const known = _list("brands").map((b) => b.slug);
    const extra = [...used].filter((s) => !known.includes(s)).sort();
    return [...known, ...extra]
      .filter((s) => used.has(s))
      .sort((a, b) => (a === "lainnya") - (b === "lainnya"))
      .map(brand);
  }

  /** Kategori yang punya produk (di tab ini), urut seperti di admin. */
  function categories(products) {
    const used = new Set(products.map((p) => p.category));
    const known = _list("categories").map((c) => c.slug);
    const extra = [...used].filter((s) => !known.includes(s)).sort();
    return [...known, ...extra].filter((s) => used.has(s)).map(category);
  }

  return Object.freeze({ brand, category, brands, categories });
})();

/** Kategori & brand yang ditampilkan untuk tiap tab. */
function filterOptionsFor(type) {
  const products = ProductService.getAll().filter(
    (p) => type === "semua" || p.type === type,
  );
  const promo = products.filter((p) => p.badge === "Promo").length;
  const withCount = (key) => (o) => ({
    ...o,
    count: products.filter((p) => p[key] === o.id).length,
  });
  return {
    categories: [
      ALL_CATEGORIES,
      ...Catalog.categories(products).map(withCount("category")),
      ...(promo ? [{ ...PROMO_CATEGORY, count: promo }] : []),
    ],
    brands: [ALL_BRANDS, ...Catalog.brands(products).map(withCount("brand"))],
  };
}

/**
 * Batas slider dan pilihan cepat harga untuk satu tab, dihitung dari harga
 * produknya. Null bila harganya tidak bervariasi (tidak ada yang bisa disaring).
 */
function priceRangeFor(type) {
  const prices = ProductService.getAll()
    .filter((p) => type === "semua" || p.type === type)
    .map((p) => p.price)
    .sort((a, b) => a - b);
  if (!prices.length || prices[0] === prices[prices.length - 1]) return null;

  const lowest = prices[0];
  const highest = prices[prices.length - 1];
  const span = highest - lowest;
  const step = span <= 500000 ? 5000 : span <= 2000000 ? 10000 : 50000;
  const min = Math.floor(lowest / step) * step;
  const max = Math.ceil(highest / step) * step;

  // Pilihan cepat membagi produk kira-kira sama banyak, dibulatkan ke angka
  // yang enak dibaca. Satu produk yang sangat mahal tidak merusak pembagian.
  const round = (n) => {
    const unit = n < 100000 ? 10000 : n < 500000 ? 50000 : 100000;
    return Math.round(n / unit) * unit;
  };
  const cuts = [1 / 3, 2 / 3]
    .map((q) => round(prices[Math.floor(prices.length * q)]))
    .filter((c, i, all) => c > min && c < max && all.indexOf(c) === i);
  const edges = [null, ...cuts, null];
  const presets = !cuts.length
    ? []
    : edges
        .slice(1)
        .map((to, i) => ({ from: edges[i], to }))
        .filter((r) =>
          prices.some((p) => p >= (r.from ?? 0) && p <= (r.to ?? Infinity)),
        );
  return { min, max, step, presets };
}
