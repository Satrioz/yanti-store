// Kategori & brand diatur pemilik di panel admin (Brand & Kategori) dan
// dikirim lewat /api/v1/store. Lihat Catalog di bawah.

const ALL_CATEGORIES = Object.freeze({ id: "semua", label: "🌟 Semua" });
const PROMO_CATEGORY = Object.freeze({ id: "promo", label: "🔥 Promo" });
const ALL_BRANDS = Object.freeze({
  id: "semua",
  label: "🌟 Semua Brand",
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

/** Harga min & max untuk range slider */
const PRICE_RANGE = Object.freeze({
  min: 0,
  max: 350000,
  step: 5000,
});

const DEFAULT_FILTER = Object.freeze({
  category: "semua",
  brand: "semua",
  type: "semua",
  sort: "default",
  query: "",
  priceMin: PRICE_RANGE.min,
  priceMax: PRICE_RANGE.max,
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
  const hasPromo = products.some((p) => p.badge === "Promo");
  return {
    categories: [
      ALL_CATEGORIES,
      ...Catalog.categories(products),
      ...(hasPromo ? [PROMO_CATEGORY] : []),
    ],
    brands: [ALL_BRANDS, ...Catalog.brands(products)],
  };
}
