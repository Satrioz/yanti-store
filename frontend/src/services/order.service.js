const OrderService = (() => {
  function validate({ customerName, customerPhone, address }) {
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
    if (!address.trim())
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
          items: order.items.map((i) => ({
            product_id: i.id,
            color: i.color,
            size: i.size,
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

    const waUrl = `https://wa.me/${AppConfig.STORE_WA}?text=${encodeURIComponent(
      _buildWAMessage(saved),
    )}`;
    let waOpened = false;
    if (waWin && !waWin.closed) {
      waWin.opener = null;
      waWin.location.href = waUrl;
      waOpened = true;
    }
    return { success: true, order: saved, waUrl, waOpened };
  }

  function _buildWAMessage(order) {
    const lines = order.items
      .map((i) => {
        const v = [i.color, i.size].filter(Boolean).join(", ");
        return `• ${i.emoji} ${i.name}${v ? ` (${v})` : ""} x${i.qty} = ${formatRp(i.price * i.qty)}`;
      })
      .join("\n");
    return [
      `🛍️ *PESANAN BARU #${order.id} - Yanti Store*`,
      "",
      `👤 *Nama:* ${order.customerName}`,
      `📱 *WA:* ${order.customerPhone}`,
      `📍 *Alamat:* ${order.address}`,
      order.note ? `📝 *Catatan:* ${order.note}` : null,
      "",
      "*Detail Pesanan:*",
      lines,
      "",
      `💰 *Total: ${formatRp(order.total)}*`,
      "",
      "Terima kasih sudah berbelanja! 🙏",
    ]
      .filter((l) => l !== null)
      .join("\n");
  }

  return Object.freeze({ validate, submit });
})();
