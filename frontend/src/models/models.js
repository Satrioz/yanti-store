function _str(value, fallback = "") {
  return value === undefined || value === null || value === ""
    ? fallback
    : String(value);
}

function createVariant(raw) {
  return {
    id: Number(raw.id) || 0,
    color: _str(raw.color),
    size: _str(raw.size),
    stock: Math.max(0, Number(raw.stock) || 0),
  };
}

function createProduct(raw) {
  const variants = Array.isArray(raw.variants)
    ? raw.variants.map(createVariant)
    : [];
  return {
    id: Number(raw.id) || 0,
    name: _str(raw.name),
    category: _str(raw.category, "wanita"),
    brand: _str(raw.brand, "lainnya"),
    type: _str(raw.type, "fashion"),
    price: Number(raw.price) || 0,
    emoji: _str(raw.emoji, "👗"),
    badge: _str(raw.badge) || null,
    desc: _str(raw.desc),
    image: _str(raw.image),
    thumb: _str(raw.thumb),
    variants,
    stock: variants.reduce((s, v) => s + v.stock, 0),
  };
}

/** "Hitam · M" tanpa bagian kosong. */
function variantLabel(v, sep = " · ") {
  return [v.color, v.size].filter(Boolean).join(sep);
}

function createCartItem(product, variant) {
  return {
    key: `v${variant.id}`,
    id: product.id,
    variantId: variant.id,
    name: product.name,
    emoji: product.emoji,
    thumb: product.thumb,
    price: product.price,
    color: variant.color,
    size: variant.size,
    qty: 1,
  };
}

function createFilterState() {
  return { ...DEFAULT_FILTER };
}

function createOrder(items, form) {
  const subtotal = items.reduce((sum, i) => sum + i.price * i.qty, 0);
  return {
    items,
    subtotal,
    shippingFee: form.shippingFee || 0,
    total: subtotal + (form.shippingFee || 0),
    customerName: form.customerName,
    customerPhone: form.customerPhone,
    address: form.address,
    note: form.note || "",
    deliveryMethod: form.deliveryMethod,
    zoneId: form.zoneId || 0,
    location: form.location || "",
    paymentMethod: form.paymentMethod,
  };
}

/** Converts the API's order (snake_case, server prices) to the frontend shape. */
function createOrderFromApi(raw) {
  return {
    id: Number(raw.id) || 0,
    items: (raw.items || []).map((i) => ({
      id: Number(i.product_id) || 0,
      name: _str(i.name),
      emoji: _str(i.emoji),
      price: Number(i.price) || 0,
      color: _str(i.color),
      size: _str(i.size),
      qty: Number(i.qty) || 0,
    })),
    subtotal: Number(raw.subtotal) || 0,
    shippingFee: Number(raw.shipping_fee) || 0,
    total: Number(raw.total) || 0,
    customerName: _str(raw.customer_name),
    customerPhone: _str(raw.customer_phone),
    address: _str(raw.address),
    note: _str(raw.note),
    deliveryMethod: _str(raw.delivery_method),
    zoneName: _str(raw.zone_name),
    location: _str(raw.location), // "" | "wa" | "lat,lng"
    paymentMethod: _str(raw.payment_method),
  };
}

const DELIVERY_LABELS = Object.freeze({
  ambil: "Ambil di toko",
  antar: "Diantar",
  luar: "Luar daerah (ongkir via WA)",
});
const PAYMENT_LABELS = Object.freeze({
  cod: "Bayar di tempat (COD)",
  transfer: "Transfer / QRIS",
});
