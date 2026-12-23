const OrderService = (() => {
  function validate({ customerName, customerPhone, address, deliveryMethod, zoneId }) {
    if (!customerName.trim())
      return { valid: false, message: "⚠️ Nama lengkap harus diisi." };
    if (!customerPhone.trim())
      return { valid: false, message: "⚠️ Nomor WhatsApp harus diisi." };
    if (!/^\d{8,15}$/.test(customerPhone.trim())) {
      return {
        valid: false,
        message: "⚠️ Nomor WhatsApp tidak valid (8–15 digit angka).",
      };
    }
    if (deliveryMethod === "antar" && !zoneId)
      return { valid: false, message: "⚠️ Pilih daerah pengiriman." };
    if (deliveryMethod !== "ambil" && !address.trim())
      return { valid: false, message: "⚠️ Alamat pengiriman harus diisi." };
    return { valid: true, message: "" };
  }

  /**
   * Simpan pesanan ke server, lalu buka WhatsApp toko berisi detail pesanan.
   *
   * Harus dipanggil langsung dari event klik: tab WhatsApp dibuka *sebelum*
   * request ke server, karena browser memblokir window.open() yang dipanggil
   * setelah await.
   *
   * @returns {Promise<{success: true, order: object, waUrl: string, waOpened: boolean}
   *                  | {success: false, message: string}>}
   */
  async function submit(order) {
    const waWin = window.open("", "_blank");

    let saved;
    try {
      const raw = await apiFetch("/orders", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          customer_name: order.customerName,
          customer_phone: order.customerPhone,
          address: order.address,
          note: order.note,
          delivery_method: order.deliveryMethod,
          zone_id: order.zoneId,
          payment_method: order.paymentMethod,
          items: order.items.map((i) => ({
            product_id: i.id,
            variant_id: i.variantId,
            qty: i.qty,
          })),
        }),
      });
      saved = createOrderFromApi(raw);
    } catch (err) {
      console.error("Order API error:", err);
      waWin?.close();
      const message =
        err.name === "AbortError" || err instanceof TypeError
          ? "Tidak bisa terhubung ke server. Periksa koneksi lalu coba lagi."
          : err.message;
      return { success: false, message };
    }

    const waUrl = StoreService.waLink(buildWAMessage(saved));
    let waOpened = false;
    if (waWin && !waWin.closed) {
      waWin.opener = null;
      waWin.location.href = waUrl;
      waOpened = true;
    }
    return { success: true, order: saved, waUrl, waOpened };
  }

  function buildWAMessage(order) {
    const lines = order.items
      .map((i) => {
        const v = variantLabel(i, ", ");
        return `• ${i.emoji} ${i.name}${v ? ` (${v})` : ""} x${i.qty} = ${formatRp(i.price * i.qty)}`;
      })
      .join("\n");
    const delivery =
      DELIVERY_LABELS[order.deliveryMethod] +
      (order.zoneName ? ` — ${order.zoneName}` : "");
    const shipping =
      order.deliveryMethod === "luar"
        ? "mohon info ongkirnya"
        : order.shippingFee
          ? formatRp(order.shippingFee)
          : "gratis";
    return [
      `🛍️ *PESANAN BARU #${order.id} - ${StoreService.get().name}*`,
      "",
      `👤 *Nama:* ${order.customerName}`,
      `📱 *WA:* ${order.customerPhone}`,
      `🚚 *Pengiriman:* ${delivery}`,
      order.address ? `📍 *Alamat:* ${order.address}` : null,
      `💳 *Pembayaran:* ${PAYMENT_LABELS[order.paymentMethod]}`,
      order.note ? `📝 *Catatan:* ${order.note}` : null,
      "",
      "*Detail Pesanan:*",
      lines,
      "",
      `Subtotal: ${formatRp(order.subtotal)}`,
      `Ongkir: ${shipping}`,
      `💰 *Total: ${formatRp(order.total)}*`,
      "",
      "Terima kasih sudah berbelanja! 🙏",
    ]
      .filter((l) => l !== null)
      .join("\n");
  }

  return Object.freeze({ validate, submit, buildWAMessage });
})();
