// Service worker: halaman toko tetap terbuka saat sinyal hilang.
//
// - Halaman, CSS, JS, data produk: ambil dari jaringan dulu (selalu terbaru),
//   pakai salinan tersimpan hanya kalau offline.
// - Foto produk: nama filenya unik, jadi boleh langsung dari cache.
// - Panel admin dan pengiriman pesanan tidak pernah di-cache.
//
// Naikkan VERSION bila daftar SHELL berubah.
const VERSION = "yanti-v3";
const SHELL = [
  "/index.html",
  "/shop.html",
  "/manifest.webmanifest",
  "/assets/css/style.css",
  "/assets/icons/icon-192.png",
  "/assets/fonts/dm-sans-latin.woff2",
  "/assets/fonts/playfair-display-latin.woff2",
  "/src/config/app.config.js",
  "/src/constants/app.constants.js",
  "/src/models/models.js",
  "/src/repositories/product.repository.js",
  "/src/services/product.service.js",
  "/src/services/store.service.js",
  "/src/services/cart.service.js",
  "/src/services/order.service.js",
  "/src/services/wishlist.service.js",
  "/src/services/confirm.service.js",
  "/src/utils/ui.utils.js",
  "/src/ui/components/components.js",
  "/src/ui/views/views.js",
  "/src/ui/views/shop.view.js",
  "/src/common.js",
  "/src/app.js",
  "/src/shop.js",
];

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches
      .open(VERSION)
      .then((c) => c.addAll(SHELL))
      .then(() => self.skipWaiting()),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) =>
        Promise.all(keys.filter((k) => k !== VERSION).map((k) => caches.delete(k))),
      )
      .then(() => self.clients.claim()),
  );
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  const url = new URL(req.url);
  if (req.method !== "GET" || url.origin !== location.origin) return;
  if (url.pathname.startsWith("/admin") || url.pathname === "/sw.js") return;

  if (url.pathname.startsWith("/uploads/")) {
    event.respondWith(cacheFirst(req));
    return;
  }
  if (req.mode === "navigate") {
    // /produk/12 offline → shop.html?produk=12. Harus dialihkan, karena alamat
    // CSS dan JS di shop.html relatif terhadap "/".
    const product = url.pathname.match(/^\/produk\/(\d+)/)?.[1];
    if (product) {
      event.respondWith(
        fetch(req).catch(() => Response.redirect(`/shop.html?produk=${product}`)),
      );
      return;
    }
    const fallback = url.pathname === "/" ? "/index.html" : url.pathname;
    event.respondWith(networkFirst(req, fallback));
    return;
  }
  event.respondWith(networkFirst(req));
});

async function networkFirst(req, fallbackPath) {
  const cache = await caches.open(VERSION);
  try {
    const res = await fetch(req);
    if (res.ok && res.type === "basic") cache.put(req, res.clone());
    return res;
  } catch (err) {
    const hit =
      (await cache.match(req, { ignoreSearch: true })) ||
      (fallbackPath && (await cache.match(fallbackPath)));
    if (hit) return unredirected(hit);
    throw err;
  }
}

/**
 * Server mengalihkan /index.html ke "/", dan browser menolak salinan hasil
 * pengalihan untuk membuka halaman. Buat ulang jawabannya tanpa tanda itu.
 */
function unredirected(res) {
  if (!res.redirected) return res;
  return new Response(res.body, { status: res.status, headers: res.headers });
}

async function cacheFirst(req) {
  const cache = await caches.open(VERSION);
  const hit = await cache.match(req);
  if (hit) return hit;
  const res = await fetch(req);
  if (res.ok) cache.put(req, res.clone());
  return res;
}
