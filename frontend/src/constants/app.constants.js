// ── Kategori & Brand (tab "Semua") ──────────────────────────────────────────

const CATEGORIES = Object.freeze([
  { id: "semua", label: "🌟 Semua" },
  { id: "wanita", label: "🧕 Wanita" },
  { id: "pria", label: "👘 Pria" },
  { id: "anak", label: "👦 Anak-anak" },
  { id: "makeup", label: "💄 Makeup" },
  { id: "skincare", label: "🧴 Skincare" },
  { id: "perawatan", label: "✨ Perawatan" },
  { id: "promo", label: "🔥 Promo" },
]);

const BRANDS = Object.freeze([
  { id: "semua", label: "🌟 Semua Brand", color: null },
  { id: "rabbani", label: "Rabbani", color: "#1a5276" },
  { id: "nibras", label: "Nibras", color: "#6c3483" },
  { id: "wardah", label: "Wardah", color: "#1a7a4a" },
  { id: "lainnya", label: "Lainnya", color: "#7a5c7e" },
]);

// ── Kategori per tipe ─────────────────────────────────────────────────────────

const FASHION_CATEGORIES = Object.freeze([
  { id: "semua", label: "🌟 Semua" },
  { id: "wanita", label: "🧕 Wanita" },
  { id: "pria", label: "👘 Pria" },
  { id: "anak", label: "👦 Anak-anak" },
  { id: "promo", label: "🔥 Promo" },
]);

const BEAUTY_CATEGORIES = Object.freeze([
  { id: "semua", label: "🌟 Semua" },
  { id: "makeup", label: "💄 Makeup" },
  { id: "skincare", label: "🧴 Skincare" },
  { id: "perawatan", label: "✨ Perawatan" },
  { id: "promo", label: "🔥 Promo" },
]);

// ── Brand per tipe ────────────────────────────────────────────────────────────

const FASHION_BRANDS = Object.freeze([
  { id: "semua", label: "🌟 Semua Brand", color: null },
  { id: "rabbani", label: "Rabbani", color: "#1a5276" },
  { id: "nibras", label: "Nibras", color: "#6c3483" },
  { id: "lainnya", label: "Lainnya", color: "#7a5c7e" },
]);

const BEAUTY_BRANDS = Object.freeze([
  { id: "semua", label: "🌟 Semua Brand", color: null },
  { id: "wardah", label: "Wardah", color: "#1a7a4a" },
  { id: "lainnya", label: "Lainnya", color: "#7a5c7e" },
]);

// ── Sort ──────────────────────────────────────────────────────────────────────

const SORT_OPTIONS = Object.freeze([
  { id: "default", label: "Urutan Default" },
  { id: "price-asc", label: "Harga: Rendah → Tinggi" },
  { id: "price-desc", label: "Harga: Tinggi → Rendah" },
  { id: "name-asc", label: "Nama: A → Z" },
  { id: "name-desc", label: "Nama: Z → A" },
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

/** Kategori & brand yang ditampilkan untuk tiap tab. */
function filterOptionsFor(type) {
  if (type === "beauty")
    return { categories: BEAUTY_CATEGORIES, brands: BEAUTY_BRANDS };
  if (type === "fashion")
    return { categories: FASHION_CATEGORIES, brands: FASHION_BRANDS };
  return { categories: CATEGORIES, brands: BRANDS };
}
