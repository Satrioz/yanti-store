const UIUtils = (() => {
  function formatRp(amount) {
    return "Rp " + (Number(amount) || 0).toLocaleString("id-ID");
  }

  const _ESC = {
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    '"': "&quot;",
    "'": "&#39;",
  };
  /** Escape teks sebelum dimasukkan ke HTML (isi elemen maupun atribut). */
  function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (c) => _ESC[c]);
  }

  let _timer = null;
  function showToast(msg) {
    const el = document.getElementById("toast");
    const m = document.getElementById("toast-msg");
    if (!el || !m) return;
    m.textContent = msg;
    el.classList.add("show");
    clearTimeout(_timer);
    _timer = setTimeout(
      () => el.classList.remove("show"),
      AppConfig.TOAST_DURATION_MS,
    );
  }

  // Jendela yang sedang terbuka, yang paling atas di akhir.
  const _layers = [];

  /** Hanya jendela paling atas yang bisa dipakai; sisanya dikunci (inert). */
  function _lockBackground() {
    const top = _layers.at(-1)?.el;
    for (const el of document.body.children) {
      // Latar keranjang tetap bisa diketuk; toast & tanda offline tetap dibacakan.
      if (el.matches("script, .cart-overlay, #toast, #offline-bar")) continue;
      el.inert = Boolean(top) && el !== top;
    }
    document.body.style.overflow = top ? "hidden" : "";
  }

  /** Buka jendela (modal, keranjang, wishlist) dan pindahkan fokus ke dalamnya. */
  function openModal(id) {
    const el = document.getElementById(id);
    if (!el || el.classList.contains("open")) return;
    _layers.push({ el, opener: document.activeElement });
    el.classList.add("open");
    _lockBackground();
    el.focus({ preventScroll: true });
  }

  /** Tutup jendela dan kembalikan fokus ke tombol yang membukanya. */
  function closeModal(id) {
    const i = _layers.findIndex((l) => l.el.id === id);
    if (i < 0) return;
    const [{ el, opener }] = _layers.splice(i, 1);
    el.classList.remove("open");
    _lockBackground();
    opener?.focus?.({ preventScroll: true });
  }

  function isModalOpen(id) {
    return document.getElementById(id)?.classList.contains("open") ?? false;
  }

  function setHtml(id, html) {
    const el = document.getElementById(id);
    if (el) el.innerHTML = html;
  }

  function setText(id, text) {
    const el = document.getElementById(id);
    if (el) el.textContent = text;
  }

  function toggleHidden(id, hide) {
    document.getElementById(id)?.classList.toggle("hidden", hide);
  }

  return Object.freeze({
    formatRp,
    escapeHtml,
    showToast,
    openModal,
    closeModal,
    isModalOpen,
    setHtml,
    setText,
    toggleHidden,
  });
})();

function formatRp(amount) {
  return UIUtils.formatRp(amount);
}

/** Singkatan UIUtils.escapeHtml untuk dipakai di template string. */
function esc(value) {
  return UIUtils.escapeHtml(value);
}
