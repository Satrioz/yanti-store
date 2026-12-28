// Backend (backend/internal/repository/seed_products.go) adalah satu-satunya
// sumber data produk. Jalankan server Go sebelum membuka halaman.

/** fetch() ke API dengan timeout. Melempar Error berisi pesan dari server bila gagal. */
async function apiFetch(endpoint, options = {}) {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), AppConfig.API_TIMEOUT_MS);
  try {
    const res = await fetch(`${AppConfig.API_BASE_URL}${endpoint}`, {
      ...options,
      signal: ctrl.signal,
    });
    let json = null;
    try {
      json = await res.json();
    } catch (err) {
      // Body bukan JSON: lanjut. Selain itu koneksi putus di tengah jawaban.
      if (!(err instanceof SyntaxError)) throw err;
    }
    if (!res.ok || !json?.success) {
      throw new Error(json?.error || `Server error ${res.status}`);
    }
    return json.data;
  } finally {
    clearTimeout(timer);
  }
}

const ProductRepository = (() => {
  async function getAll() {
    const raw = await apiFetch("/products");
    return raw.map(createProduct);
  }

  async function getById(id) {
    const raw = await apiFetch(`/products/${id}`);
    return createProduct(raw);
  }

  return Object.freeze({ getAll, getById });
})();
