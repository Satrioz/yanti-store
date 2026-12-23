const AppConfig = Object.freeze({
  // Toko dan API disajikan oleh server Go yang sama, jadi cukup path relatif.
  API_BASE_URL: "/api/v1",
  API_TIMEOUT_MS: 8000,
  PHONE_MAX_LENGTH: 15,
  TOAST_DURATION_MS: 2800,
  // Sama dengan MaxQtyPerItem di backend/internal/service/order_service.go
  MAX_QTY_PER_ITEM: 99,
  CART_STORAGE_KEY: "yanti_cart_v2",
  WISHLIST_STORAGE_KEY: "yanti_wishlist",
});
