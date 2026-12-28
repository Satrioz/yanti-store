// Aturan: setiap nilai dinamis yang masuk ke HTML wajib lewat esc().
// Jangan menaruh string data di dalam atribut onclick. Simpan di data-*
// lalu baca lewat this.dataset / this.closest(...).dataset.

const Components = (() => {
  const _count = (n) => (n == null ? "" : ` <span class="pill__count">${Number(n)}</span>`);

  // ── Filter pills ──────────────────────────────────────────────────────────

  function categoryPills(cats, activeId) {
    return cats
      .map(
        (c) => `
      <button class="pill ${c.id === activeId ? "active" : ""}" data-id="${esc(c.id)}"
        onclick="FilterView.setCategory(this.dataset.id, this)">${esc(c.label)}${_count(c.count)}</button>
    `,
      )
      .join("");
  }

  function brandPills(brnds, activeId) {
    return brnds
      .map(
        (b) => `
      <button class="pill brand-pill ${b.id === activeId ? "active" : ""}"
        data-id="${esc(b.id)}"${/^#[0-9a-f]{6}$/i.test(b.color || "") ? ` style="--brand:${b.color}"` : ""}
        onclick="FilterView.setBrand(this.dataset.id, this)">${esc(b.label)}${_count(b.count)}</button>
    `,
      )
      .join("");
  }

  function sortOptions(activeId) {
    return SORT_OPTIONS.map(
      (s) => `
      <option value="${esc(s.id)}" ${s.id === activeId ? "selected" : ""}>${esc(s.label)}</option>
    `,
    ).join("");
  }

  // ── Shared bits ───────────────────────────────────────────────────────────

  function _brandTag(product) {
    const brand = ProductService.getBrandMeta(product);
    if (!/^#[0-9a-f]{6}$/i.test(brand.color || "") || product.brand === "lainnya")
      return "";
    return `<span class="product-card__brand"
      style="color:${brand.color};background:${brand.color}18">${esc(brand.label)}</span>`;
  }

  function _variantText(item, sep) {
    return [item.color, item.size].filter(Boolean).join(sep);
  }

  /** Foto produk (thumbnail) bila ada, kalau tidak emoji. */
  function _media(item, { full = false } = {}) {
    const src = full ? item.image || item.thumb : item.thumb;
    if (!src) return esc(item.emoji);
    return `<img src="${esc(src)}" alt="${esc(item.name)}" loading="lazy" decoding="async" class="media-img" />`;
  }

  // ── Product card ──────────────────────────────────────────────────────────

  function productCard(product) {
    const isWish = WishlistService.has(product.id);
    const shortDesc =
      product.desc.length > 62
        ? product.desc.substring(0, 62) + "…"
        : product.desc;

    return `
      <div class="product-card fade-in-up" onclick="ProductModalView.open(${product.id})">
        ${product.badge ? `<div class="product-card__badge">${esc(product.badge)}</div>` : ""}
        <div class="product-card__wish-btn" onclick="event.stopPropagation()">
          ${_wishBtn(product.id, isWish)}
        </div>
        <div class="product-card__img ${product.type === "beauty" ? "product-card__img--beauty" : ""}">
          ${_media(product)}
        </div>
        <div class="product-card__body">
          ${_brandTag(product)}
          <h3 class="product-card__name">${esc(product.name)}</h3>
          <p class="product-card__desc">${esc(shortDesc)}</p>
          <p class="product-card__price">${formatRp(product.price)}</p>
          <button class="btn-add-cart"
            onclick="event.stopPropagation(); ProductModalView.open(${product.id})">
            Lihat Detail
          </button>
        </div>
      </div>`;
  }

  // ── Product modal ─────────────────────────────────────────────────────────

  /**
   * Isi modal produk. Pilihan warna & ukuran diambil dari varian produk;
   * ProductModalView mengatur mana yang aktif/nonaktif sesuai stok.
   */
  function productModalBody(product) {
    const isWish = WishlistService.has(product.id);
    const colors = [...new Set(product.variants.map((v) => v.color))].filter(Boolean);
    const sizes = [...new Set(product.variants.map((v) => v.size))].filter(Boolean);

    const optionBtns = (values, group) =>
      values
        .map(
          (v) => `
      <button type="button" class="option-btn" data-group="${group}" data-value="${esc(v)}"
        onclick="ProductModalView.selectOption(this)">${esc(v)}</button>`,
        )
        .join("");

    const section = (label, values, group) =>
      values.length
        ? `<div class="pmodal__section">
          <p class="pmodal__section-label">${label}</p>
          <div class="option-group" id="${group}-group">${optionBtns(values, group)}</div>
        </div>`
        : "";

    return `
      <div class="pmodal__close-btn">
        <span class="pmodal__close-title">${esc(product.name)}</span>
        <button class="pmodal__close" onclick="ProductModalView.close()" aria-label="Tutup">✕</button>
      </div>
      <div class="pmodal__img ${product.image ? "pmodal__img--photo" : ""} ${product.type === "beauty" ? "pmodal__img--beauty" : ""}">${_media(product, { full: true })}</div>
      <div class="pmodal__body">
        <div class="pmodal__meta">
          ${product.badge ? `<span class="product-card__badge" style="position:static;display:inline-block;margin-right:6px">${esc(product.badge)}</span>` : ""}
          ${_brandTag(product)}
        </div>
        <h2 class="pmodal__name" id="pmodal-name">${esc(product.name)}</h2>
        <p class="pmodal__price">${formatRp(product.price)}</p>
        <div id="pmodal-stock">${stockBadge(product.stock)}</div>
        <p class="pmodal__desc">${esc(product.desc)}</p>
        ${section("Pilih Warna", colors, "color")}
        ${section("Pilih Ukuran", sizes, "size")}
        <button type="button" class="pmodal__share" onclick="ProductModalView.share(${product.id})">
          📤 Bagikan ke WhatsApp
        </button>
        <div class="pmodal__actions">
          <button class="btn-primary pmodal__btn-cart" id="pmodal-cart-btn"
            onclick="ProductModalView.addToCart(${product.id})">
            🛒 Tambah ke Keranjang
          </button>
          ${_wishBtnLabel(product.id, isWish)}
        </div>
      </div>`;
  }

  // ── Cart ──────────────────────────────────────────────────────────────────

  function cartEmpty() {
    return `<div class="cart-empty">
      <div class="cart-empty__icon">🛒</div>
      <p class="cart-empty__text">Keranjang masih kosong</p>
      <p class="cart-empty__sub">Tambahkan produk yang Anda suka.</p>
    </div>`;
  }

  function cartActions(totalCount, selectedCount) {
    if (totalCount === 0) return "";
    const allSelected = selectedCount === totalCount;
    return `
      <div class="cart-actions">
        <label class="cart-actions__select-all">
          <input type="checkbox" id="cart-select-all" ${allSelected ? "checked" : ""}
            onchange="CartView.toggleSelectAll(this.checked)" />
          <span>Pilih semua (${totalCount})</span>
        </label>
        <div class="cart-actions__right">
          ${
            selectedCount > 0
              ? `
            <span class="cart-actions__selected-info">${selectedCount} dipilih</span>
            <button class="cart-actions__delete-btn"
              onclick="CartView.deleteSelected()">🗑️ Hapus (${selectedCount})</button>
          `
              : ""
          }
        </div>
      </div>`;
  }

  function cartItem(item, isSelected) {
    const variant = _variantText(item, " · ");
    const keyOf = "this.closest('.cart-item').dataset.key";
    return `
      <div class="cart-item ${isSelected ? "cart-item--selected" : ""}" data-key="${esc(item.key)}">
        <label class="cart-item__checkbox-wrap">
          <input type="checkbox" class="cart-checkbox"
            aria-label="Pilih ${esc(item.name)} untuk dipesan"
            ${isSelected ? "checked" : ""} onchange="CartView.toggleSelect(${keyOf},this.checked)" />
        </label>
        <div class="cart-item__img">${_media(item)}</div>
        <div class="cart-item__info">
          <p class="cart-item__name">${esc(item.name)}</p>
          ${variant ? `<p class="cart-item__variant">${esc(variant)}</p>` : ""}
          <p class="cart-item__price">${formatRp(item.price)}</p>
          <div class="qty-controls">
            <button class="qty-btn" onclick="CartView.changeQty(${keyOf},-1)" aria-label="Kurangi">−</button>
            <span class="qty-value">${item.qty}</span>
            <button class="qty-btn" onclick="CartView.changeQty(${keyOf},1)" aria-label="Tambah"
              ${item.canIncrease ? "" : 'disabled style="opacity:0.4;cursor:not-allowed" title="Stok tidak cukup"'}>+</button>
          </div>
        </div>
        <div class="cart-item__controls">
          <button class="cart-item__remove" onclick="CartView.removeItem(${keyOf})" aria-label="Hapus">✕</button>
          <span class="cart-item__subtotal">${formatRp(item.price * item.qty)}</span>
        </div>
      </div>`;
  }

  // ── Order / success ───────────────────────────────────────────────────────

  function _orderLines(items, rowClass) {
    return items
      .map((i) => {
        const v = _variantText(i, ", ");
        return `<div class="${rowClass}">
        <span>${esc(i.emoji)} ${esc(i.name)}${v ? ` (${esc(v)})` : ""} ×${i.qty}</span>
        <span>${formatRp(i.price * i.qty)}</span>
      </div>`;
      })
      .join("");
  }

  /**
   * Ringkasan pesanan di form: item, ongkir sesuai pilihan pengiriman, total.
   * Ongkir tidak pernah ditulis "Gratis" sebelum pembeli memilih sendiri.
   */
  function orderSummary(items, { subtotal, shippingFee, deliveryMethod, zoneId }) {
    const pending = !deliveryMethod || (deliveryMethod === "antar" && !zoneId);
    const outside = deliveryMethod === "luar";
    const shipping = !deliveryMethod
      ? "Pilih pengiriman dulu"
      : pending
        ? "Pilih daerah dulu"
        : outside
          ? "Dikabari lewat WhatsApp"
          : shippingFee
            ? formatRp(shippingFee)
            : deliveryMethod === "ambil"
              ? "Tidak ada (ambil di toko)"
              : "Gratis";
    return (
      _orderLines(items, "order-summary-item") +
      `<div class="order-summary-item order-summary__sub"><span>Subtotal</span><span>${formatRp(subtotal)}</span></div>
       <div class="order-summary-item order-summary__sub ${pending ? "order-summary__pending" : ""}"><span>Ongkir</span><span>${shipping}</span></div>
       <div class="order-summary__total"><span>Total${pending || outside ? " <small>belum termasuk ongkir</small>" : ""}</span><span>${formatRp(subtotal + (shippingFee || 0))}</span></div>`
    );
  }

  function orderSuccess(order, waUrl, waOpened) {
    // Luar daerah: totalnya belum final, jadi rekening jangan ditampilkan dulu.
    const outside = order.deliveryMethod === "luar";
    const bankInfo = outside
      ? "Jangan transfer dulu. Ongkir kami cek, lalu total akhir dan cara bayarnya kami kabari lewat WhatsApp."
      : order.paymentMethod === "transfer"
        ? StoreService.get().bank_info
        : "";
    const waNote = waOpened
      ? `📲 WhatsApp toko sudah dibuka di tab baru. Tekan <strong>Kirim</strong> di sana
         agar pesanan Anda sampai ke penjual.`
      : `⚠️ WhatsApp belum terbuka otomatis. Tekan tombol di bawah lalu
         <strong>Kirim</strong> pesannya ke penjual.`;
    return `
      <div class="order-success">
        <div class="order-success__icon">🎉</div>
        <h2 class="order-success__title" id="success-title">Pesanan #${order.id} Tersimpan!</h2>
        <p class="order-success__sub">Terima kasih <strong>${esc(order.customerName)}</strong>!<br/>
          Pesanan Anda akan segera kami proses.</p>
        <div class="order-success__summary">
          ${_orderLines(order.items, "order-success__item")}
          ${order.shippingFee ? `<div class="order-success__item"><span>Ongkir${order.zoneName ? ` (${esc(order.zoneName)})` : ""}</span><span>${formatRp(order.shippingFee)}</span></div>` : ""}
          <div class="order-success__total">
            <span>Total${order.deliveryMethod === "luar" ? " <small>belum termasuk ongkir</small>" : ""}</span><span>${formatRp(order.total)}</span>
          </div>
        </div>
        <p class="order-success__meta">
          🚚 ${esc(DELIVERY_LABELS[order.deliveryMethod] || "")} · 💳 ${esc(PAYMENT_LABELS[order.paymentMethod] || "")}
        </p>
        ${bankInfo ? `<div class="order-success__bank"><strong>Info pembayaran:</strong><br/>${esc(bankInfo)}</div>` : ""}
        <p class="order-success__note">${waNote}</p>
        ${
          order.location === "wa"
            ? `<p class="order-success__location"><strong>Jangan lupa kirim lokasi.</strong>
          Di chat WhatsApp toko, tekan ikon 📎 (iPhone: ＋), pilih <strong>Lokasi</strong>,
          lalu <strong>Kirim lokasi Anda saat ini</strong>.</p>`
            : ""
        }
        <a class="btn-primary btn-primary--green" style="margin-top:16px;width:100%;display:block;text-align:center"
          href="${esc(waUrl)}" target="_blank" rel="noopener">
          📲 ${waOpened ? "Buka WhatsApp Lagi" : "Buka WhatsApp"}
        </a>
        <button class="btn-outline" style="margin-top:10px;width:100%"
          onclick="SuccessView.close()">Lanjut Belanja</button>
      </div>`;
  }

  // ── Wishlist ──────────────────────────────────────────────────────────────

  function wishlistEmpty() {
    return `<div class="cart-empty">
      <div class="cart-empty__icon">🤍</div>
      <p class="cart-empty__text">Wishlist masih kosong</p>
      <p class="cart-empty__sub">Tap ❤️ pada produk untuk menyimpannya!</p>
    </div>`;
  }

  function wishlistItem(product) {
    const soldOut = product.stock === 0;
    // Stok habis: tetap disimpan (tanda "Stok habis"), tanpa tombol beli.
    const action = soldOut
      ? ""
      : `<button class="btn-add-cart" style="font-size:.78rem;padding:7px 12px"
          onclick="WishlistView.moveToCart(${product.id})">+ Keranjang</button>`;
    return `
      <div class="wishlist-item ${soldOut ? "wishlist-item--soldout" : ""}">
        <div class="wishlist-item__img">${_media(product)}</div>
        <div class="wishlist-item__info">
          <p class="wishlist-item__name">${esc(product.name)}</p>
          <p class="wishlist-item__price">${formatRp(product.price)}${
            soldOut ? ` <span class="wishlist-item__soldout">Stok habis</span>` : ""
          }</p>
          <div class="wishlist-item__actions">
            ${action}
            <button class="wishlist-item__remove" aria-label="Hapus dari wishlist"
              onclick="WishlistView.remove(${product.id})">✕</button>
          </div>
        </div>
      </div>`;
  }

  // ── Skeleton & error ──────────────────────────────────────────────────────

  function skeletonGrid(count = 8) {
    return Array.from(
      { length: count },
      () => `
      <div class="skeleton-card">
        <div class="skeleton skeleton--img"></div>
        <div class="skeleton-card__body">
          <div class="skeleton skeleton--badge"></div>
          <div class="skeleton skeleton--title"></div>
          <div class="skeleton skeleton--desc"></div>
          <div class="skeleton skeleton--price"></div>
          <div class="skeleton skeleton--btn"></div>
        </div>
      </div>`,
    ).join("");
  }

  function loadError() {
    return `
      <div class="empty-state load-error">
        <div class="empty-state__icon">📡</div>
        <p class="empty-state__text">Produk gagal dimuat</p>
        <p class="empty-state__sub">Periksa koneksi internet, lalu coba lagi.</p>
        <button class="btn-primary" style="margin-top:14px" onclick="location.reload()">
          🔄 Coba Lagi
        </button>
      </div>`;
  }

  // ── Private helpers ───────────────────────────────────────────────────────

  function stockBadge(stock) {
    if (stock === 0)
      return `<div class="stock-badge stock-badge--empty">❌ Stok Habis</div>`;
    if (stock <= 5)
      return `<div class="stock-badge stock-badge--low">⚠️ Sisa ${stock} item</div>`;
    return `<div class="stock-badge stock-badge--ok">✅ Stok: ${stock} item</div>`;
  }

  function wishIcon(isWish) {
    return isWish ? "❤️" : "🤍";
  }

  function wishPillInner(isWish) {
    return `${wishIcon(isWish)} <span>${isWish ? "Tersimpan" : "Wishlist"}</span>`;
  }

  function _wishBtn(id, isWish) {
    return `
      <button
        class="btn-wishlist-circle ${isWish ? "btn-wishlist-circle--active" : ""}"
        data-wish-id="${id}"
        onclick="WishlistView.toggle(${id})"
        aria-label="${isWish ? "Hapus dari wishlist" : "Tambah ke wishlist"}">
        ${wishIcon(isWish)}
      </button>`;
  }

  function _wishBtnLabel(id, isWish) {
    return `
      <button
        class="btn-wishlist-pill ${isWish ? "btn-wishlist-pill--active" : ""}"
        data-wish-id="${id}"
        onclick="WishlistView.toggle(${id})">
        ${wishPillInner(isWish)}
      </button>`;
  }

  // ── Price Range Slider ────────────────────────────────────────────────────

  /** 70000 → "70rb", 1250000 → "1,25jt" */
  function _shortRp(n) {
    return n >= 1000000
      ? (n / 1000000).toLocaleString("id-ID", { maximumFractionDigits: 2 }) + "jt"
      : (n / 1000).toLocaleString("id-ID") + "rb";
  }

  /** Rentang harga dalam kata; null berarti tanpa batas di sisi itu. */
  function priceLabel(from, to) {
    if (from === null) return `s.d. ${_shortRp(to)}`;
    if (to === null) return `${_shortRp(from)} ke atas`;
    return `${_shortRp(from)} – ${_shortRp(to)}`;
  }

  /** range dari priceRangeFor(); null = harga tidak perlu disaring. */
  function priceFilter(range) {
    if (!range) return "";
    const slider = (id, value, handler, label) => `
          <input type="range" class="price-range-input" id="${id}"
            min="${range.min}" max="${range.max}" step="${range.step}" value="${value}"
            oninput="FilterView.${handler}(this.value)" aria-label="${label}" />`;
    const presets = range.presets
      .map(
        (p) => `
          <button class="price-preset" aria-pressed="false"
            data-from="${p.from ?? ""}" data-to="${p.to ?? ""}"
            onclick="FilterView.togglePreset(this)">${priceLabel(p.from, p.to)}</button>`,
      )
      .join("");

    return `
      <div class="price-filter">
        <div class="price-filter__header">
          <span class="shop-filter-label">Harga</span>
          <span class="price-filter__val" id="price-label"></span>
        </div>
        <div class="price-filter__presets">${presets}</div>
        <div class="price-slider-wrap">
          <div class="price-slider-track">
            <div class="price-slider-fill" id="price-slider-fill"></div>
          </div>
          ${slider("price-range-min", range.min, "setPriceMin", "Harga terendah")}
          ${slider("price-range-max", range.max, "setPriceMax", "Harga tertinggi")}
        </div>
      </div>`;
  }

  // ── Active Filter Tags ────────────────────────────────────────────────────

  function activeFilterTags(filter) {
    const tags = [];
    const catLabel =
      filter.category !== "semua" && Catalog.category(filter.category).label;
    const brandLabel =
      filter.brand !== "semua" && Catalog.brand(filter.brand).label;
    const isPriceFiltered =
      filter.priceMin !== null || filter.priceMax !== null;

    const tag = (label, onclick) =>
      `<span class="active-tag">${label} <button onclick="${onclick}" aria-label="Hapus filter">✕</button></span>`;

    if (catLabel)
      tags.push(tag(esc(catLabel), "FilterView.setCategory('semua',null)"));
    if (brandLabel)
      tags.push(tag(esc(brandLabel), "FilterView.setBrand('semua',null)"));
    if (isPriceFiltered)
      tags.push(
        tag(
          priceLabel(filter.priceMin, filter.priceMax),
          "FilterView.resetPrice()",
        ),
      );
    if (filter.query)
      tags.push(tag(`🔍 "${esc(filter.query)}"`, "FilterView.clearQuery()"));

    return tags.join("");
  }

  // ── View Toggle ───────────────────────────────────────────────────────────

  function viewToggle(activeView) {
    return `
      <div class="view-toggle">
        <button class="view-btn ${activeView === "grid" ? "active" : ""}"
          onclick="FilterView.setView('grid')" title="Tampilan Grid" aria-label="Grid view">
          <svg width="14" height="14" viewBox="0 0 14 14">
            <rect x="0" y="0" width="6" height="6" rx="1.5" fill="currentColor"/>
            <rect x="8" y="0" width="6" height="6" rx="1.5" fill="currentColor"/>
            <rect x="0" y="8" width="6" height="6" rx="1.5" fill="currentColor"/>
            <rect x="8" y="8" width="6" height="6" rx="1.5" fill="currentColor"/>
          </svg>
        </button>
        <button class="view-btn ${activeView === "list" ? "active" : ""}"
          onclick="FilterView.setView('list')" title="Tampilan List" aria-label="List view">
          <svg width="14" height="14" viewBox="0 0 14 14">
            <rect x="0" y="1"   width="14" height="2.5" rx="1.25" fill="currentColor"/>
            <rect x="0" y="5.5" width="14" height="2.5" rx="1.25" fill="currentColor"/>
            <rect x="0" y="10"  width="14" height="2.5" rx="1.25" fill="currentColor"/>
          </svg>
        </button>
      </div>`;
  }

  // ── Product List Item (for list view) ────────────────────────────────────

  function productListItem(product) {
    const [stockClass, stockText] =
      product.stock === 0
        ? ["empty", "Stok habis"]
        : product.stock <= 5
          ? ["low", `Sisa ${product.stock}`]
          : ["ok", `Stok ${product.stock}`];

    return `
      <div class="product-list-item ${product.stock === 0 ? "product-list-item--empty" : ""} fade-in-up"
        onclick="ProductModalView.open(${product.id})">
        <div class="product-list-item__img ${product.type === "beauty" ? "product-card__img--beauty" : ""}">
          ${_media(product)}
          ${product.badge ? `<span class="product-card__badge">${esc(product.badge)}</span>` : ""}
        </div>
        <div class="product-list-item__body">
          ${_brandTag(product)}
          <h3 class="product-list-item__name">${esc(product.name)}</h3>
          <p class="product-list-item__desc">${esc(product.desc)}</p>
          <p class="list-stock list-stock--${stockClass}">${stockText}</p>
          <div class="product-list-item__foot">
            <p class="product-list-item__price">${formatRp(product.price)}</p>
            <button class="btn-add-cart product-list-item__btn" aria-label="Lihat detail ${esc(product.name)}"
              onclick="event.stopPropagation(); ProductModalView.open(${product.id})">
              Lihat<span> Detail</span>
            </button>
          </div>
        </div>
        <div class="product-list-item__wish" onclick="event.stopPropagation()">
          ${_wishBtn(product.id, WishlistService.has(product.id))}
        </div>
      </div>`;
  }

  return Object.freeze({
    categoryPills,
    brandPills,
    sortOptions,
    productCard,
    productModalBody,
    cartEmpty,
    cartActions,
    cartItem,
    orderSummary,
    orderSuccess,
    wishlistEmpty,
    wishlistItem,
    skeletonGrid,
    loadError,
    stockBadge,
    wishIcon,
    wishPillInner,
    priceFilter,
    activeFilterTags,
    viewToggle,
    productListItem,
  });
})();
