// ── FilterView ────────────────────────────────────────────────────────────────

const FilterView = (() => {
  let _filter = createFilterState();

  function render() {
    const { categories, brands } = filterOptionsFor(_filter.type);
    UIUtils.setHtml(
      "category-pills",
      Components.categoryPills(categories, _filter.category),
    );
    UIUtils.setHtml(
      "brand-pills",
      Components.brandPills(brands, _filter.brand),
    );
    const sel = document.getElementById("sort-select");
    if (sel) sel.innerHTML = Components.sortOptions(_filter.sort);
    _renderPrice();
    _renderLabel();
    ProductGridView.render(_filter);
  }

  function _renderLabel() {
    const catLabel = Catalog.category(_filter.category).label;
    const brandLabel = Catalog.brand(_filter.brand).label;
    let text = "Semua produk";
    if (_filter.category !== "semua" && _filter.brand !== "semua")
      text = `${brandLabel} · ${catLabel}`;
    else if (_filter.brand !== "semua") text = `Brand: ${brandLabel}`;
    else if (_filter.category !== "semua") text = `Kategori: ${catLabel}`;
    UIUtils.setText("active-filter-label", text);
  }

  function setCategory(id, el) {
    _filter.category = id;
    _markActivePill("category-pills", id, el);
    _renderLabel();
    ProductGridView.render(_filter);
  }

  function setBrand(id, el) {
    _filter.brand = id;
    _markActivePill("brand-pills", id, el);
    _renderLabel();
    ProductGridView.render(_filter);
  }

  function setSort(val) {
    _filter.sort = val;
    ProductGridView.render(_filter);
  }
  // Pill di-klik langsung (el) atau dari tombol ✕ di tag filter (el = null).
  function _markActivePill(containerId, id, el) {
    document.querySelectorAll(`#${containerId} .pill`).forEach((p) => {
      p.classList.toggle("active", el ? p === el : p.dataset.id === id);
    });
  }

  function setQuery(q) {
    _filter.query = q;
    ProductGridView.render(_filter);
  }
  function clearQuery() {
    const sb = document.getElementById("search-box");
    if (sb) sb.value = "";
    setQuery("");
  }
  function setType(type) {
    _filter.type = type;
  }

  function reset() {
    // Tab dan pilihan tampilan (kotak/daftar) bukan filter: jangan ikut direset.
    const { type, view } = _filter;
    _filter = Object.assign(createFilterState(), { type, view });

    const sb = document.getElementById("search-box");
    if (sb) sb.value = "";
    const sel = document.getElementById("sort-select");
    if (sel) sel.value = "default";
  }

  function getCurrentFilter() {
    return { ..._filter };
  }

  // ── Price filter ──────────────────────────────────────────────────────────

  // Batas mengikuti harga produk di tab yang aktif. Pegangan slider di ujung
  // berarti "tanpa batas" (null), bukan angka.
  let _range = null;

  function _renderPrice() {
    _range = priceRangeFor(_filter.type);
    UIUtils.setHtml("price-range-wrap", Components.priceFilter(_range));
    _updatePriceUI();
  }

  function _applyPrice(from, to) {
    _filter.priceMin = from !== null && from > _range.min ? from : null;
    _filter.priceMax = to !== null && to < _range.max ? to : null;
    _updatePriceUI();
    ProductGridView.render(_filter);
  }

  // Kedua pegangan selalu berjarak minimal satu langkah.
  function setPriceMin(val) {
    const max = _filter.priceMax ?? _range.max;
    _applyPrice(Math.min(Number(val), max - _range.step), _filter.priceMax);
  }

  function setPriceMax(val) {
    const min = _filter.priceMin ?? _range.min;
    _applyPrice(_filter.priceMin, Math.max(Number(val), min + _range.step));
  }

  const _bound = (text) => (text === "" ? null : Number(text));

  /** Pilihan cepat; ditekan lagi untuk membatalkan. */
  function togglePreset(el) {
    if (el.getAttribute("aria-pressed") === "true") resetPrice();
    else _applyPrice(_bound(el.dataset.from), _bound(el.dataset.to));
  }

  function resetPrice() {
    if (_range) _applyPrice(null, null);
  }

  function _updatePriceUI() {
    if (!_range) return;
    const min = _filter.priceMin ?? _range.min;
    const max = _filter.priceMax ?? _range.max;
    const pct = (v) => ((v - _range.min) / (_range.max - _range.min)) * 100;

    UIUtils.setText("price-label", `${formatRp(min)} – ${formatRp(max)}`);
    for (const [id, value] of [["price-range-min", min], ["price-range-max", max]]) {
      const el = document.getElementById(id);
      if (!el) continue;
      el.value = value;
      el.setAttribute("aria-valuetext", formatRp(value));
    }
    // Saat keduanya berdempetan di kanan, pegangan kiri yang harus bisa ditarik.
    const minEl = document.getElementById("price-range-min");
    if (minEl) minEl.style.zIndex = pct(min) > 50 ? "2" : "";

    const fill = document.getElementById("price-slider-fill");
    if (fill) {
      fill.style.left = pct(min) + "%";
      fill.style.right = 100 - pct(max) + "%";
    }
    document.querySelectorAll(".price-preset").forEach((b) => {
      const on =
        _bound(b.dataset.from) === _filter.priceMin &&
        _bound(b.dataset.to) === _filter.priceMax;
      b.setAttribute("aria-pressed", String(on));
    });
  }

  // ── View toggle ───────────────────────────────────────────────────────────

  function setView(view) {
    _filter.view = view;
    UIUtils.setHtml("view-toggle-wrap", Components.viewToggle(view));
    ProductGridView.render(_filter);
  }
  return Object.freeze({
    render,
    setCategory,
    setBrand,
    setSort,
    setQuery,
    clearQuery,
    setType,
    reset,
    getCurrentFilter,
    setPriceMin,
    setPriceMax,
    togglePreset,
    resetPrice,
    setView,
  });
})();

// ── ProductGridView ───────────────────────────────────────────────────────────

const ProductGridView = (() => {
  function render(filter) {
    const filtered = ProductService.getFiltered(filter);
    const grid = document.getElementById("product-grid");
    const empty = document.getElementById("empty-state");
    const count = document.getElementById("result-count");

    if (count) count.textContent = `${filtered.length} produk`;
    if (typeof FilterSheet !== "undefined") FilterSheet.update(filter, filtered.length);

    // Update active tags
    UIUtils.setHtml("active-filter-tags", Components.activeFilterTags(filter));

    if (filtered.length === 0) {
      if (grid) grid.innerHTML = "";
      if (grid) grid.className = "product-grid";
      empty?.classList.remove("hidden");
      return;
    }
    empty?.classList.add("hidden");

    // Switch between grid and list view
    const isGrid = !filter.view || filter.view === "grid";
    if (grid) {
      grid.className = isGrid ? "product-grid" : "product-list-view";
      grid.innerHTML = isGrid
        ? filtered.map(Components.productCard).join("")
        : filtered.map(Components.productListItem).join("");
    }
  }
  return Object.freeze({ render });
})();

// ── ProductModalView ──────────────────────────────────────────────────────────

const ProductModalView = (() => {
  const ID = "product-modal";
  let _product = null;
  let _color = "";
  let _size = "";

  function open(productId) {
    const p = ProductService.getById(productId);
    if (!p) return;
    _product = p;
    // Mulai dari varian pertama yang masih ada stoknya (atau varian pertama).
    const first = p.variants.find((v) => v.stock > 0) ?? p.variants[0] ?? {};
    _color = first.color ?? "";
    _size = first.size ?? "";
    UIUtils.setHtml("product-modal-content", Components.productModalBody(p));
    _refresh();
    UIUtils.openModal(ID);
  }

  function close() {
    UIUtils.closeModal(ID);
    // Kembalikan URL /produk/{id} ke halaman toko biasa.
    if (/^\/produk\/\d+/.test(location.pathname)) {
      history.replaceState({}, "", "/shop.html");
    }
  }

  function _findVariant(color, size) {
    return _product?.variants.find((v) => v.color === color && v.size === size) ?? null;
  }

  function selectedVariant() {
    return _findVariant(_color, _size);
  }

  function selectOption(el) {
    if (el.dataset.group === "color") {
      _color = el.dataset.value;
      // Ukuran lama tidak ada/habis untuk warna ini → pilih ukuran lain yang tersedia.
      const cur = _findVariant(_color, _size);
      if (!cur || cur.stock === 0) {
        const alt =
          _product.variants.find((v) => v.color === _color && v.stock > 0) ??
          _product.variants.find((v) => v.color === _color);
        if (alt) _size = alt.size;
      }
    } else {
      _size = el.dataset.value;
    }
    _refresh();
  }

  /** Tandai pilihan aktif, coret yang habis, perbarui stok & tombol. */
  function _refresh() {
    const p = _product;
    if (!p) return;
    document.querySelectorAll("#product-modal .option-btn").forEach((btn) => {
      const group = btn.dataset.group;
      const value = btn.dataset.value;
      btn.classList.toggle("active", group === "color" ? value === _color : value === _size);
      // Warna: habis bila semua ukurannya habis. Ukuran: habis untuk warna terpilih.
      const soldOut =
        group === "color"
          ? !p.variants.some((v) => v.color === value && v.stock > 0)
          : !p.variants.some((v) => v.size === value && v.color === _color && v.stock > 0);
      btn.classList.toggle("option-btn--soldout", soldOut);
      btn.title = soldOut ? "Stok habis" : "";
    });

    const v = selectedVariant();
    const btn = document.getElementById("pmodal-cart-btn");
    UIUtils.setHtml("pmodal-stock", Components.stockBadge(v ? v.stock : 0));
    if (!btn) return;
    let label = "🛒 Tambah ke Keranjang";
    let disabled = false;
    if (!v) {
      label = "Pilihan tidak tersedia";
      disabled = true;
    } else if (v.stock === 0) {
      label = "❌ Stok Habis";
      disabled = true;
    } else if (CartService.remainingFor(v.id) === 0) {
      label = "✅ Semua stok sudah di keranjang";
      disabled = true;
    }
    btn.textContent = label;
    btn.disabled = disabled;
    btn.classList.toggle("is-disabled", disabled);
  }

  function addToCart(productId) {
    const p = ProductService.getById(productId);
    const v = selectedVariant();
    if (!p || !v) return;
    const result = CartService.addItem(p, v);
    if (!result.ok) {
      UIUtils.showToast(result.message);
      return;
    }
    const label = variantLabel(v);
    UIUtils.showToast(`${p.emoji} ${p.name}${label ? ` (${label})` : ""} ditambahkan!`);
    WishlistView.addedToCart(productId);
    close();
  }

  /** Bagikan link produk: menu bagikan bawaan HP, atau langsung ke WhatsApp. */
  async function share(productId) {
    const p = ProductService.getById(productId);
    if (!p) return;
    const url = `${location.origin}/produk/${p.id}`;
    const text = `${p.name} — ${formatRp(p.price)} di ${StoreService.get().name}`;
    if (navigator.share) {
      try {
        await navigator.share({ title: p.name, text, url });
        return;
      } catch (err) {
        if (err.name === "AbortError") return;
      }
    }
    window.open(
      `https://wa.me/?text=${encodeURIComponent(`${text}\n${url}`)}`,
      "_blank",
      "noopener",
    );
  }

  return Object.freeze({ open, close, selectOption, addToCart, share });
})();

// ── CartView ──────────────────────────────────────────────────────────────────

const CartView = (() => {
  // Barang yang dicentang: hanya ini yang dipesan (atau dihapus sekaligus).
  let _selected = new Set();

  function render({ items, count }) {
    _selected = new Set(
      [..._selected].filter((k) => items.some((i) => i.key === k)),
    );

    // Badges
    _setBadge("cart-count", count);
    _setBadge("bottom-cart-count", count);

    UIUtils.toggleHidden("cart-footer", count === 0);

    if (count === 0) {
      UIUtils.setHtml("cart-actions-bar", "");
      UIUtils.setHtml("cart-items-list", Components.cartEmpty());
    } else {
      _renderSelection();
      UIUtils.setHtml(
        "cart-items-list",
        items.map((i) => Components.cartItem(i, _selected.has(i.key))).join(""),
      );
    }
  }

  /** Barang yang dicentang beserta totalnya, untuk form pesanan. */
  function getSelection() {
    const items = CartService.getSnapshot().items.filter((i) => _selected.has(i.key));
    return { items, total: items.reduce((s, i) => s + i.price * i.qty, 0) };
  }

  /** Bar "Pilih semua", total, dan tombol pesan mengikuti centang. */
  function _renderSelection() {
    const { items, total } = getSelection();
    const none = items.length === 0;
    UIUtils.setHtml(
      "cart-actions-bar",
      Components.cartActions(CartService.getSnapshot().items.length, items.length),
    );
    UIUtils.setText(
      "cart-total-label",
      none ? "Belum ada yang dipilih" : `Total ${items.length} produk dipilih`,
    );
    UIUtils.setText("cart-total", UIUtils.formatRp(total));
    // Tombol "Lanjut Pesan" baru muncul setelah ada yang dicentang.
    UIUtils.toggleHidden("cart-order-btn", none);
  }

  function _setBadge(id, count) {
    const el = document.getElementById(id);
    if (!el) return;
    el.textContent = count;
    el.classList.toggle("hidden", count === 0);
  }

  function open() {
    document.getElementById("cart-sidebar")?.classList.add("open");
    document.getElementById("cart-overlay")?.classList.add("open");
    document.body.style.overflow = "hidden";
  }

  function close() {
    document.getElementById("cart-sidebar")?.classList.remove("open");
    document.getElementById("cart-overlay")?.classList.remove("open");
    document.body.style.overflow = "";
  }

  function isOpen() {
    return (
      document.getElementById("cart-sidebar")?.classList.contains("open") ??
      false
    );
  }

  function toggleSelect(key, checked) {
    if (checked) {
      _selected.add(key);
    } else {
      _selected.delete(key);
    }
    _renderSelection();
    document
      .querySelector(`.cart-item[data-key="${CSS.escape(key)}"]`)
      ?.classList.toggle("cart-item--selected", checked);
  }

  function toggleSelectAll(checked) {
    const { items } = CartService.getSnapshot();
    if (checked) {
      items.forEach((i) => _selected.add(i.key));
    } else {
      _selected.clear();
    }
    _renderSelection();
    UIUtils.setHtml(
      "cart-items-list",
      items.map((i) => Components.cartItem(i, _selected.has(i.key))).join(""),
    );
  }

  function removeItem(key) {
    const item = CartService.getSnapshot().items.find((i) => i.key === key);
    ConfirmService.show({
      title: "Hapus Item?",
      message: `Hapus "${item?.name ?? "item ini"}" dari keranjang?`,
      confirmLabel: "Ya, Hapus",
      onConfirm: () => {
        _selected.delete(key);
        CartService.removeItem(key);
        UIUtils.showToast("🗑️ Item dihapus dari keranjang");
      },
    });
  }

  function changeQty(key, delta) {
    if (delta === -1) {
      const item = CartService.getSnapshot().items.find((i) => i.key === key);
      if (item && item.qty === 1) {
        ConfirmService.show({
          title: "Hapus Item?",
          message: `"${item.name}" akan dihapus dari keranjang.`,
          confirmLabel: "Ya, Hapus",
          onConfirm: () => {
            _selected.delete(key);
            CartService.removeItem(key);
            UIUtils.showToast("🗑️ Item dihapus dari keranjang");
          },
        });
        return;
      }
    }
    const result = CartService.changeQty(key, delta);
    if (!result.ok && result.message) UIUtils.showToast(result.message);
  }

  function deleteSelected() {
    if (_selected.size === 0) return;
    const n = _selected.size;
    ConfirmService.show({
      title: `Hapus ${n} Item?`,
      message: `Hapus ${n} item yang dipilih dari keranjang?`,
      confirmLabel: `Ya, Hapus ${n} Item`,
      onConfirm: () => {
        const keys = [..._selected];
        _selected.clear();
        CartService.removeSelected(keys);
        UIUtils.showToast(`🗑️ ${keys.length} item dihapus`);
      },
    });
  }

  return Object.freeze({
    render,
    open,
    close,
    isOpen,
    getSelection,
    toggleSelect,
    toggleSelectAll,
    removeItem,
    changeQty,
    deleteSelected,
  });
})();

// ── OrderView ─────────────────────────────────────────────────────────────────

const OrderView = (() => {
  const ID = "order-modal";

  function open() {
    if (CartView.getSelection().items.length === 0) {
      UIUtils.showToast("☑️ Centang dulu produk yang mau dipesan.");
      return;
    }
    CartView.close();
    _renderZones();
    refresh();
    UIUtils.openModal(ID);
  }

  function close() {
    UIUtils.closeModal(ID);
  }
  function isOpen() {
    return UIUtils.isModalOpen(ID);
  }

  function _renderZones() {
    const zones = StoreService.zones();
    const select = document.getElementById("order-zone");
    const antar = document.getElementById("choice-antar");
    antar?.classList.toggle("hidden", zones.length === 0);
    if (!select) return;
    const current = select.value;
    select.innerHTML =
      `<option value="">— Pilih daerah —</option>` +
      zones
        .map(
          (z) =>
            `<option value="${z.id}">${esc(z.name)} · ${z.fee ? formatRp(z.fee) : "Gratis"}</option>`,
        )
        .join("");
    select.value = current;
  }

  function _radio(name) {
    return document.querySelector(`input[name="${name}"]:checked`)?.value ?? "";
  }

  /** Pilihan pembeli; "" berarti belum memilih (tidak ada pilihan bawaan). */
  function _choices() {
    const deliveryMethod = _radio("order-delivery");
    let zoneId = 0;
    let shippingFee = 0;
    if (deliveryMethod === "antar") {
      zoneId = Number(document.getElementById("order-zone")?.value) || 0;
      shippingFee = StoreService.zones().find((z) => z.id === zoneId)?.fee ?? 0;
    }
    const shipped = deliveryMethod === "antar" || deliveryMethod === "luar";
    const locationChoice = shipped ? _radio("order-location") : "";
    const location =
      locationChoice === "gps" ? (_geo?.coords ?? "") : locationChoice === "wa" ? "wa" : "";
    return {
      deliveryMethod, zoneId, shippingFee, shipped, locationChoice, location,
      paymentMethod: _radio("order-payment"),
    };
  }

  /** Dipanggil saat pilihan pengiriman/lokasi/pembayaran berubah. */
  function refresh() {
    // COD tidak berlaku untuk luar daerah. Pilihannya dikosongkan, bukan
    // diganti diam-diam: pembeli yang menentukan.
    const outside = _radio("order-delivery") === "luar";
    const cod = document.querySelector('input[name="order-payment"][value="cod"]');
    if (cod) {
      cod.disabled = outside;
      if (outside) cod.checked = false;
      document.getElementById("choice-cod")?.classList.toggle("choice--disabled", outside);
      UIUtils.setText(
        "order-cod-hint",
        outside ? "tidak tersedia untuk luar daerah" : "bayar saat barang diterima",
      );
    }

    const c = _choices();
    UIUtils.toggleHidden("order-zone", c.deliveryMethod !== "antar");
    UIUtils.toggleHidden("order-shipping-fields", !c.shipped);
    UIUtils.toggleHidden("order-geo", c.locationChoice !== "gps");
    if (c.deliveryMethod !== "antar") _clearErrors(document.getElementById("order-zone"));

    const { items, total } = CartView.getSelection();
    UIUtils.setHtml(
      "order-summary",
      Components.orderSummary(items, { subtotal: total, ...c }),
    );
  }

  // ── Titik lokasi dari GPS HP ──────────────────────────────────────────────
  // Hanya diminta setelah pembeli memilihnya; browser juga bertanya izin.

  let _geo = null; // { coords: "lat,lng", accuracy } bila sudah didapat
  let _geoRequest = 0; // jawaban dari permintaan lama diabaikan

  function locate() {
    _geo = null;
    const request = ++_geoRequest;
    refresh();
    if (!navigator.geolocation || !window.isSecureContext) {
      _geoFailed("HP atau browser ini tidak bisa membagikan lokasi di sini.");
      return;
    }
    UIUtils.setHtml("order-geo", "⏳ Mencari lokasi… Tekan <strong>Izinkan</strong> bila browser bertanya.");
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => {
        if (request !== _geoRequest) return;
        _geo = {
          coords: `${coords.latitude.toFixed(6)},${coords.longitude.toFixed(6)}`,
          accuracy: Math.round(coords.accuracy),
        };
        const rough = _geo.accuracy > 200;
        UIUtils.setHtml(
          "order-geo",
          `${rough ? "⚠️ Lokasi kurang tepat" : "✅ Lokasi didapat"} (perkiraan ±${_geo.accuracy.toLocaleString("id-ID")} m).
           <a href="${esc(OrderService.mapsUrl(_geo.coords))}" target="_blank" rel="noopener">Cek di Google Maps</a>
           <button type="button" onclick="OrderView.locate()">Cari ulang</button>`,
        );
        _clearErrors(document.getElementById("order-location-group"));
      },
      (err) => {
        if (request !== _geoRequest) return;
        _geoFailed(
          err.code === err.PERMISSION_DENIED
            ? "Izin lokasi ditolak."
            : "Lokasi tidak ditemukan. Pastikan GPS menyala.",
        );
      },
      { enableHighAccuracy: true, timeout: 15000, maximumAge: 60000 },
    );
  }

  function _geoFailed(reason) {
    UIUtils.setHtml(
      "order-geo",
      `⚠️ ${esc(reason)} <button type="button" onclick="OrderView.locate()">Coba lagi</button>
       atau pilih kirim lewat chat WhatsApp.`,
    );
  }

  // ── Pesan error di bawah kolom yang salah ────────────────────────────────

  function _clearErrors(el) {
    if (el === null) return;
    const scope = document.getElementById(ID);
    const targets = el ? [el] : scope?.querySelectorAll(".is-invalid") ?? [];
    targets.forEach((input) => {
      input.classList.remove("is-invalid");
      input.removeAttribute("aria-invalid");
      input.removeAttribute("aria-describedby");
      document.getElementById(`${input.id}-error`)?.remove();
    });
  }

  function _showError(fieldId, message) {
    const input = fieldId && document.getElementById(fieldId);
    if (!input) {
      UIUtils.showToast(`⚠️ ${message}`);
      return;
    }
    const msg = document.createElement("p");
    msg.className = "field-error";
    msg.id = `${fieldId}-error`;
    msg.setAttribute("role", "alert");
    msg.textContent = message;
    input.classList.add("is-invalid");
    input.setAttribute("aria-invalid", "true");
    input.setAttribute("aria-describedby", msg.id);
    input.insertAdjacentElement("afterend", msg);
    input.scrollIntoView({ block: "center", behavior: "smooth" });
    // Kelompok pilihan tidak bisa difokus: pindah ke pilihan pertamanya.
    const target = input.matches("fieldset")
      ? input.querySelector("input:checked, input:not(:disabled)")
      : input;
    target?.focus({ preventScroll: true });
  }

  // Pesan hilang begitu kolomnya diperbaiki.
  ["input", "change"].forEach((type) =>
    document.addEventListener(type, (e) => {
      const invalid = e.target.closest?.(".is-invalid");
      if (invalid) _clearErrors(invalid);
    }),
  );

  let _submitting = false;

  async function submit() {
    if (_submitting) return;
    const formData = {
      customerName: document.getElementById("order-name")?.value.trim() ?? "",
      customerPhone: document.getElementById("order-wa")?.value.trim() ?? "",
      address: document.getElementById("order-address")?.value.trim() ?? "",
      note: document.getElementById("order-note")?.value.trim() ?? "",
      ..._choices(),
    };
    if (!formData.shipped) formData.address = "";
    _clearErrors();
    const { valid, message, field } = OrderService.validate(formData);
    if (!valid) {
      _showError(field, message);
      return;
    }

    const { items } = CartView.getSelection();
    if (items.length === 0) {
      UIUtils.showToast("⚠️ Belum ada produk yang dipilih.");
      return;
    }
    const order = createOrder(items, formData);

    const btn = document.getElementById("order-submit-btn");
    _submitting = true;
    if (btn) {
      btn.disabled = true;
      btn.dataset.label = btn.textContent;
      btn.textContent = "⏳ Mengirim pesanan...";
    }
    let result;
    try {
      // Dipanggil langsung (tanpa await sebelumnya) supaya tab WhatsApp tidak diblokir.
      result = await OrderService.submit(order);
    } finally {
      _submitting = false;
      if (btn) {
        btn.disabled = false;
        btn.textContent = btn.dataset.label;
      }
    }

    if (result.success) {
      // Yang tidak dicentang tetap di keranjang.
      CartService.removeSelected(items.map((i) => i.key));
      close();
      ["order-name", "order-wa", "order-address", "order-note"].forEach(
        (id) => {
          const el = document.getElementById(id);
          if (el) el.value = "";
        },
      );
      // Pesanan berikutnya mulai kosong lagi, termasuk lokasi.
      document
        .querySelectorAll("#order-modal input[type=radio]")
        .forEach((r) => (r.checked = false));
      _geo = null;
      SuccessView.open(result.order, result.waUrl, result.waOpened);
    } else {
      UIUtils.showToast(`❌ Gagal mengirim pesanan: ${result.message}`);
      // Pesanan mungkin sudah tersimpan dan menahan stoknya sendiri: jangan ubah
      // keranjang, supaya kiriman ulangnya tetap sama.
      if (result.unsure) return;
      // Stok di server bisa berubah: muat ulang agar keranjang ikut menyesuaikan.
      ProductService.init()
        .then(() => {
          CartService.syncWithProducts();
          refresh();
        })
        .catch(() => {});
    }
  }

  return Object.freeze({ open, close, isOpen, refresh, locate, submit });
})();

// ── SuccessView ───────────────────────────────────────────────────────────────

const SuccessView = (() => {
  const ID = "success-modal";
  function open(order, waUrl, waOpened) {
    UIUtils.setHtml(
      "success-modal-content",
      Components.orderSuccess(order, waUrl, waOpened),
    );
    UIUtils.openModal(ID);
  }
  function close() {
    UIUtils.closeModal(ID);
  }
  return Object.freeze({ open, close });
})();

// ── WishlistView ──────────────────────────────────────────────────────────────

const WishlistView = (() => {
  function render({ products, count }) {
    // Badges
    _setBadge("wishlist-count", count);
    _setBadge("bottom-wishlist-count", count);

    UIUtils.setHtml(
      "wishlist-items-list",
      products.length === 0
        ? Components.wishlistEmpty()
        : products.map(Components.wishlistItem).join(""),
    );
    document
      .getElementById("wishlist-footer")
      ?.classList.toggle("hidden", products.length === 0);

    _syncWishBtns();
  }

  /** Kirim daftar wishlist + link pemulihannya lewat WhatsApp (pilih chat sendiri). */
  function share() {
    const products = WishlistService.getProducts();
    if (products.length === 0) return;
    const store = StoreService.get()?.name || "Yanti Store";
    const lines = products.map(
      (p) => `• ${p.name} — ${formatRp(p.price)}${p.stock === 0 ? " (stok habis)" : ""}`,
    );
    const text =
      `*Wishlist ${store}*\n${lines.join("\n")}\n\n` +
      `Buka lagi daftar ini: ${WishlistService.shareUrl()}`;
    window.open(`https://wa.me/?text=${encodeURIComponent(text)}`, "_blank", "noopener");
  }

  function _setBadge(id, count) {
    const el = document.getElementById(id);
    if (!el) return;
    el.textContent = count;
    el.classList.toggle("hidden", count === 0);
  }

  function open() {
    document.getElementById("wishlist-sidebar")?.classList.add("open");
    document.getElementById("wishlist-overlay")?.classList.add("open");
    document.body.style.overflow = "hidden";
  }

  function close() {
    document.getElementById("wishlist-sidebar")?.classList.remove("open");
    document.getElementById("wishlist-overlay")?.classList.remove("open");
    document.body.style.overflow = "";
  }

  function isOpen() {
    return (
      document.getElementById("wishlist-sidebar")?.classList.contains("open") ??
      false
    );
  }

  function toggle(productId) {
    const wasWish = WishlistService.has(productId);
    WishlistService.toggle(productId);
    const p = ProductService.getById(productId);

    UIUtils.showToast(
      wasWish
        ? `🤍 ${p?.name} dihapus dari wishlist`
        : `❤️ ${p?.name} ditambahkan ke wishlist!`,
    );
  }

  /** Samakan semua tombol wishlist (kartu, list, modal) dengan isi wishlist, tanpa render ulang grid. */
  function _syncWishBtns() {
    document.querySelectorAll("[data-wish-id]").forEach((btn) => {
      const isWish = WishlistService.has(Number(btn.dataset.wishId));
      const isPill = btn.classList.contains("btn-wishlist-pill");
      btn.classList.toggle(
        isPill ? "btn-wishlist-pill--active" : "btn-wishlist-circle--active",
        isWish,
      );
      btn.setAttribute(
        "aria-label",
        isWish ? "Hapus dari wishlist" : "Tambah ke wishlist",
      );
      // Pill dengan teks ("Tersimpan"/"Wishlist") vs. ikon saja.
      btn.innerHTML = btn.querySelector("span")
        ? Components.wishPillInner(isWish)
        : Components.wishIcon(isWish);
    });
  }

  function remove(productId) {
    WishlistService.remove(productId);
    UIUtils.showToast("🤍 Dihapus dari wishlist");
  }

  // Produk yang sedang dipindah dari wishlist: baru dihapus dari wishlist
  // setelah benar-benar masuk keranjang (bukan saat modal dibuka).
  let _moving = null;

  function moveToCart(productId) {
    _moving = productId;
    close();
    ProductModalView.open(productId);
    UIUtils.showToast("🛒 Pilih varian untuk produk ini");
  }

  /** Dipanggil ProductModalView setelah produk berhasil masuk keranjang. */
  function addedToCart(productId) {
    if (_moving === productId) WishlistService.remove(productId);
    _moving = null;
  }

  return Object.freeze({
    share,
    render,
    open,
    close,
    isOpen,
    toggle,
    remove,
    moveToCart,
    addedToCart,
  });
})();

// ── HeroView ──────────────────────────────────────────────────────────────────

const HeroView = (() => {
  function render() {
    const counts = ProductService.getCountByType();
    UIUtils.setText("hero-count-fashion", `${counts.fashion} Produk`);
    UIUtils.setText("hero-count-beauty", `${counts.beauty} Produk`);
    UIUtils.setText("hero-count-promo", `${counts.promo} Promo`);
    UIUtils.setText("stat-total", String(counts.fashion + counts.beauty));
    _renderBrandNames();
  }

  /** Nama brand yang dijual per jenis (tanpa "Lainnya"). */
  function _brandNames(type) {
    const products = ProductService.getAll().filter(
      (p) => type === "semua" || p.type === type,
    );
    return Catalog.brands(products)
      .filter((b) => b.id !== "lainnya")
      .map((b) => b.label);
  }

  // [data-brands="fashion|beauty|semua"]: "A · B · C", atau dengan
  // data-join="and" untuk kalimat: "A, B dan C". Paling banyak 3 nama.
  function _renderBrandNames() {
    document.querySelectorAll("[data-brands]").forEach((el) => {
      const names = _brandNames(el.dataset.brands);
      const shown = names.slice(0, 3);
      const more = names.length > shown.length;
      let text;
      if (el.dataset.join === "and") {
        if (!names.length) text = "berbagai brand";
        else if (more) text = `${shown.join(", ")}, dan lainnya`;
        else if (shown.length === 1) text = shown[0];
        else text = `${shown.slice(0, -1).join(", ")} dan ${shown.at(-1)}`;
      } else {
        text = shown.join(" · ") + (more ? " · dll" : "");
        el.hidden = !names.length;
      }
      el.textContent = text;
    });
    UIUtils.setText("stat-brands", String(_brandNames("semua").length));
  }
  return Object.freeze({ render });
})();
