// Halaman toko (shop.html)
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
});
