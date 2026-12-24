// Kode yang dipakai bersama oleh index.html (app.js) dan shop.html (shop.js).

/**
 * Muat produk dari server lalu hubungkan keranjang & wishlist ke tampilan.
 * @returns {Promise<boolean>} false bila produk gagal dimuat.
 */
async function bootStore() {
  _watchConnection();

  // Keranjang & wishlist tersimpan di localStorage, jadi badge bisa langsung tampil.
  CartService.subscribe(CartView.render);
  WishlistService.subscribe(WishlistView.render);

  // Info toko tidak wajib: kalau gagal, pakai salinan terakhir.
  const storeReady = StoreService.init().then(() => StoreService.renderInto());

  let ok = true;
  try {
    await ProductService.init();
    if (CartService.syncWithProducts()) {
      UIUtils.showToast("ℹ️ Keranjang disesuaikan dengan harga & stok terbaru");
    }
  } catch (err) {
    console.error("Gagal memuat produk:", err);
    ok = false;
  }

  await storeReady;
  CartView.render(CartService.getSnapshot());
  WishlistView.render(WishlistService.getSnapshot());
  if (ok) _importSharedWishlist();
  _registerServiceWorker();
  _requestPersistentStorage();

  document.addEventListener("keydown", _handleKeyDown);
  _bindBackdrops();
  _initPhoneInput();
  _initBackToTop();
  return ok;
}

function _bindBackdrops() {
  const backdrops = {
    "product-modal": () => ProductModalView.close(),
    "order-modal": () => OrderView.close(),
    "confirm-modal": () => ConfirmService.cancel(),
    "success-modal": () => SuccessView.close(),
  };
  for (const [id, close] of Object.entries(backdrops)) {
    document.getElementById(id)?.addEventListener("click", (e) => {
      if (e.target.id === id) close();
    });
  }
}

function _handleKeyDown(e) {
  if (e.key !== "Escape") return;
  if (UIUtils.isModalOpen("product-modal")) {
    ProductModalView.close();
  } else if (UIUtils.isModalOpen("confirm-modal")) {
    ConfirmService.cancel();
  } else if (OrderView.isOpen()) {
    OrderView.close();
  } else if (UIUtils.isModalOpen("success-modal")) {
    SuccessView.close();
  } else if (CartView.isOpen()) {
    CartView.close();
  } else if (WishlistView.isOpen()) {
    WishlistView.close();
  }
}

function _initPhoneInput() {
  const input = document.getElementById("order-wa");
  if (!input) return;
  const ALLOWED = new Set([
    "Backspace",
    "Delete",
    "Tab",
    "Escape",
    "Enter",
    "ArrowLeft",
    "ArrowRight",
    "ArrowUp",
    "ArrowDown",
    "Home",
    "End",
  ]);
  const clean = (v) =>
    v.replace(/[^0-9]/g, "").slice(0, AppConfig.PHONE_MAX_LENGTH);

  input.addEventListener("keydown", (e) => {
    if (ALLOWED.has(e.key)) return;
    if ((e.ctrlKey || e.metaKey) && /^[acvx]$/i.test(e.key)) return;
    if (/^\d$/.test(e.key)) return;
    e.preventDefault();
  });
  input.addEventListener("input", () => {
    input.value = clean(input.value);
  });
  input.addEventListener("paste", (e) => {
    e.preventDefault();
    input.value = clean(
      (e.clipboardData ?? window.clipboardData).getData("text"),
    );
  });
}

function _initBackToTop() {
  const btn = document.getElementById("back-to-top");
  if (!btn) return;
  window.addEventListener(
    "scroll",
    () => btn.classList.toggle("visible", window.scrollY > 400),
    { passive: true },
  );
}

function smoothScrollTop() {
  window.scrollTo({ top: 0, behavior: "smooth" });
}

/**
 * Tanpa server, halaman tetap tampil dari salinan service worker. Beri tahu
 * pembeli bahwa datanya mungkin lama dan pesanan belum bisa dikirim.
 *
 * Permintaan HEAD tidak dilayani service worker, jadi jawabannya pasti dari
 * server. navigator.onLine saja tidak cukup: itu tetap true saat server mati.
 */
function _watchConnection() {
  const bar = document.getElementById("offline-bar");
  if (!bar || location.protocol === "file:") return;
  const RETRY_MS = 15000;
  let offline = false;
  let timer = 0;

  async function check() {
    clearTimeout(timer);
    const ctrl = new AbortController();
    const limit = setTimeout(() => ctrl.abort(), AppConfig.API_TIMEOUT_MS);
    let reachable = false;
    try {
      const res = await fetch("/healthz", { method: "HEAD", cache: "no-store", signal: ctrl.signal });
      reachable = res.status < 500;
    } catch {
      /* tidak terhubung */
    }
    clearTimeout(limit);
    show(!reachable);
    clearTimeout(timer); // pemeriksaan lain mungkin selesai bersamaan
    if (offline) timer = setTimeout(check, RETRY_MS);
  }

  function show(isOffline) {
    if (isOffline === offline) return;
    offline = isOffline;
    if (offline) {
      bar.innerHTML = `<span><strong>Sedang offline.</strong> Menampilkan data terakhir,
        pesanan belum bisa dikirim.</span>
        <button type="button" class="offline-bar__retry">Coba lagi</button>`;
      bar.querySelector("button").addEventListener("click", check);
      if (window.scrollY > 100) UIUtils.showToast("Sedang offline. Pesanan belum bisa dikirim.");
    } else {
      UIUtils.showToast("Sudah tersambung lagi. Muat ulang halaman untuk data terbaru.");
    }
    bar.classList.toggle("hidden", !offline);
  }

  window.addEventListener("online", check);
  window.addEventListener("offline", check);
  document.addEventListener("visibilitychange", () => {
    if (!document.hidden) check();
  });
  check();
}

// PWA: toko bisa "dipasang" di layar HP dan tetap terbuka saat sinyal hilang.
function _registerServiceWorker() {
  if (!("serviceWorker" in navigator) || location.protocol === "file:") return;
  navigator.serviceWorker.register("/sw.js").catch((err) => {
    console.warn("Service worker gagal didaftarkan:", err);
  });
}

/**
 * Link wishlist yang dibagikan (shop.html?wishlist=3,7,12): masukkan produknya
 * ke wishlist HP ini, lalu bersihkan URL supaya tidak diproses ulang.
 */
function _importSharedWishlist() {
  const url = new URL(location.href);
  const raw = url.searchParams.get("wishlist");
  if (raw === null) return;
  url.searchParams.delete("wishlist");
  history.replaceState({}, "", url);

  const ids = [...new Set(raw.split(",").map(Number).filter(Number.isInteger))].slice(0, 100);
  const { added, valid } = WishlistService.addMany(ids);
  if (valid === 0) {
    UIUtils.showToast("Produk di link ini sudah tidak dijual.");
    return;
  }
  const soldOut = ids.filter((id) => ProductService.getById(id)?.stock === 0).length;
  const gone = ids.length - valid; // diarsipkan / dihapus admin
  const notes = [];
  if (soldOut) notes.push(`${soldOut} sedang habis`);
  if (gone) notes.push(`${gone} sudah tidak dijual`);
  const head =
    added > 0
      ? `❤️ ${added} produk ditambahkan ke wishlist`
      : "❤️ Produk di link ini sudah ada di wishlist";
  UIUtils.showToast(notes.length ? `${head} (${notes.join(", ")})` : head);
  WishlistView.open();
}

/**
 * Minta browser tidak menghapus keranjang & wishlist saat memori HP penuh.
 * Chrome memutuskan sendiri tanpa bertanya; Firefox akan memunculkan
 * pertanyaan izin, jadi dilewati supaya pengunjung tidak direpotkan.
 */
function _requestPersistentStorage() {
  const storage = navigator.storage;
  if (!storage?.persist || /Firefox\//.test(navigator.userAgent)) return;
  storage
    .persisted()
    .then((done) => done || storage.persist())
    .catch(() => {});
}
