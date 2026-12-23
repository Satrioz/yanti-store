const AppConfig = Object.freeze({
  API_BASE_URL: "http://localhost:8080/api/v1",
  API_TIMEOUT_MS: 8000,
  // TODO: ganti dengan nomor WhatsApp toko yang asli (format 62xxxxxxxxxx).
  STORE_WA: "6281234567890",
  PHONE_MAX_LENGTH: 15,
  TOAST_DURATION_MS: 2800,
  // Sama dengan MaxQtyPerItem di backend/internal/service/order_service.go
  MAX_QTY_PER_ITEM: 99,
  CART_STORAGE_KEY: "yanti_cart",
  WISHLIST_STORAGE_KEY: "yanti_wishlist",
});
