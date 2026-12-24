const ShopView = (() => {
  let _activeType = "semua";

  function init() {
    const counts = ProductService.getCountByType();
    UIUtils.setText("tab-count-semua", ProductService.getAll().length);
    UIUtils.setText("tab-count-fashion", counts.fashion);
    UIUtils.setText("tab-count-beauty", counts.beauty);

    const params = new URLSearchParams(window.location.search);
    const type = params.get("type");
    _apply(["fashion", "beauty"].includes(type) ? type : "semua");
  }

  function setType(type, el) {
    document
      .querySelectorAll(".shop-tab")
      .forEach((t) => t.classList.remove("active"));
    el?.classList.add("active");
    _apply(type);

    const url = new URL(window.location.href);
    if (type === "semua") {
      url.searchParams.delete("type");
    } else {
      url.searchParams.set("type", type);
    }
    window.history.replaceState({}, "", url);
  }

  function _apply(type) {
    _activeType = type;

    // Update judul
    const titles = {
      semua: "Semua Produk",
      fashion: "👗 Muslim Fashion",
      beauty: "💄 Kosmetik Halal",
    };
    UIUtils.setText("shop-page-title", titles[type] || "Semua Produk");

    // Aktifkan tab yang benar
    const tabEl = document.getElementById(`tab-${type}`);
    if (tabEl) {
      document
        .querySelectorAll(".shop-tab")
        .forEach((t) => t.classList.remove("active"));
      tabEl.classList.add("active");
    }

    // Highlight bottom nav
    document
      .getElementById("bn-fashion")
      ?.classList.toggle("active", type === "fashion");
    document
      .getElementById("bn-beauty")
      ?.classList.toggle("active", type === "beauty");

    // Set type di filter lalu reset & render (kategori/brand mengikuti tab)
    FilterView.setType(type);
    FilterView.reset();
    FilterView.render();

    // Render view toggle
    UIUtils.setHtml("view-toggle-wrap", Components.viewToggle(FilterView.getCurrentFilter().view));
  }

  function resetFilter() {
    _apply(_activeType);
  }

  return Object.freeze({ init, setType, resetFilter });
})();

// ── FilterSheet ───────────────────────────────────────────────────────────────
// Di HP, brand & harga ada di panel bawah supaya produk langsung terlihat.
// Di layar lebar panel ini tampil biasa (CSS), fungsi di sini tidak berefek.

const FilterSheet = (() => {
  let _opener = null;

  function open() {
    _opener = document.activeElement;
    document.body.classList.add("filter-open");
    // Tunggu panel tampil (visibility) dulu, baru pindahkan fokus ke dalamnya.
    setTimeout(
      () => document.querySelector("#filter-sheet .filter-sheet__close")?.focus(),
      50,
    );
  }

  function close() {
    if (!document.body.classList.contains("filter-open")) return;
    document.body.classList.remove("filter-open");
    _opener?.focus?.();
  }

  /** Dipanggil setiap daftar produk dirender ulang. */
  function update(filter, count) {
    const active =
      (filter.brand !== "semua" ? 1 : 0) +
      (filter.priceMin !== null || filter.priceMax !== null ? 1 : 0);
    const badge = document.getElementById("filter-count-badge");
    if (badge) {
      badge.textContent = String(active);
      badge.classList.toggle("hidden", active === 0);
    }
    UIUtils.setText(
      "filter-sheet-apply",
      count === 0 ? "Tidak ada produk" : `Lihat ${count} produk`,
    );
  }

  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") close();
  });

  return Object.freeze({ open, close, update });
})();
