// Halaman beranda (index.html)
document.addEventListener("DOMContentLoaded", async () => {
  UIUtils.setHtml("fashion-grid", Components.skeletonGrid(4));
  UIUtils.setHtml("beauty-grid", Components.skeletonGrid(4));

  const ok = await bootStore();
  if (!ok) {
    UIUtils.setHtml("fashion-grid", Components.loadError());
    UIUtils.setHtml("beauty-grid", "");
    return;
  }

  HeroView.render();
  _renderFeatured();
});

function _renderFeatured() {
  UIUtils.setHtml(
    "fashion-grid",
    ProductService.getFashionFeatured(4).map(Components.productCard).join(""),
  );
  UIUtils.setHtml(
    "beauty-grid",
    ProductService.getBeautyFeatured(4).map(Components.productCard).join(""),
  );
}
