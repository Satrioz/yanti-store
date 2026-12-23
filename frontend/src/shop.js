// Halaman toko (shop.html, juga /produk/{id})
document.addEventListener("DOMContentLoaded", async () => {
  UIUtils.setHtml("product-grid", Components.skeletonGrid(8));

  const ok = await bootStore();
  if (!ok) {
    UIUtils.setHtml("product-grid", Components.loadError());
    UIUtils.setText("result-count", "");
    return;
  }

  // Baca ?type= dari URL lalu render filter & grid
  ShopView.init();

  // Link produk yang dibagikan: /produk/12 atau shop.html?produk=12
  const fromPath = location.pathname.match(/^\/produk\/(\d+)/)?.[1];
  const fromQuery = new URLSearchParams(location.search).get("produk");
  const productId = Number(fromPath || fromQuery);
  if (productId) {
    if (ProductService.getById(productId)) {
      ProductModalView.open(productId);
    } else {
      UIUtils.showToast("Produk tidak ditemukan atau sudah tidak dijual.");
    }
  }
});
