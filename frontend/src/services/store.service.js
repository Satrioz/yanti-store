// Profil toko (nama, WA, alamat, jam buka, zona ongkir) yang diatur pemilik
// di panel admin. Disimpan di localStorage supaya tetap ada saat offline.
const StoreService = (() => {
  const KEY = "yanti_store_info";
  let _info = _load() || {
    name: "Yanti Store",
    wa_number: "",
    address: "",
    hours: "",
    maps_url: "",
    bank_info: "",
    zones: [],
  };

  function _load() {
    try {
      return JSON.parse(localStorage.getItem(KEY));
    } catch {
      return null;
    }
  }

  async function init() {
    try {
      _info = await apiFetch("/store");
      localStorage.setItem(KEY, JSON.stringify(_info));
    } catch (err) {
      console.warn("Info toko memakai salinan tersimpan:", err);
    }
    return _info;
  }

  function get() {
    return _info;
  }

  function zones() {
    return Array.isArray(_info.zones) ? _info.zones : [];
  }

  function waLink(text = "") {
    const n = _info.wa_number || "";
    return `https://wa.me/${n}${text ? `?text=${encodeURIComponent(text)}` : ""}`;
  }

  /** 6281234567890 → 0812-3456-7890 */
  function waDisplay() {
    const n = (_info.wa_number || "").replace(/^62/, "0");
    return n.replace(/(\d{4})(\d{4})(\d+)/, "$1-$2-$3") || "-";
  }

  /** Isi elemen [data-store=...] dan link toko di halaman. */
  function renderInto(root = document) {
    root.querySelectorAll("[data-store]").forEach((el) => {
      const key = el.dataset.store;
      if (key === "wa") {
        el.textContent = waDisplay();
        el.href = waLink();
      } else if (_info[key]) {
        el.textContent = _info[key];
      }
    });
    const maps = document.getElementById("store-maps");
    if (maps && /^https?:\/\//.test(_info.maps_url || "")) {
      maps.href = _info.maps_url;
      maps.classList.remove("hidden");
    }
    const wa = document.getElementById("store-wa");
    if (wa) wa.href = waLink("Assalamu'alaikum, saya mau tanya produk 🙏");
    const year = document.getElementById("footer-year");
    if (year) year.textContent = new Date().getFullYear();
  }

  return Object.freeze({ init, get, zones, waLink, renderInto });
})();
