function _str(value, fallback = "") {
  return value === undefined || value === null || value === ""
    ? fallback
    : String(value);
}

function createProduct(raw) {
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
    stock: Math.max(0, Number(raw.stock) || 0),
  };
}

function createCartItem(product, color, size) {
  return {
    key: `${product.id}__${color}__${size}`,
    id: product.id,
    name: product.name,
    emoji: product.emoji,
    price: product.price,
    color,
    size,
    qty: 1,
  };
}

function createFilterState() {
  return { ...DEFAULT_FILTER };
}

function createOrder(
  items,
  { customerName, customerPhone, address, note = "" },
) {
  return {
    items,
    total: items.reduce((sum, i) => sum + i.price * i.qty, 0),
    customerName,
    customerPhone,
    address,
    note,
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
    total: Number(raw.total) || 0,
    customerName: _str(raw.customer_name),
    customerPhone: _str(raw.customer_phone),
    address: _str(raw.address),
    note: _str(raw.note),
  };
}
