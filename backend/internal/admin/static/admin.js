// Small progressive enhancements. Every page works without this file.
(function () {
  // Confirm before destructive submits: <form data-confirm="...">
  document.addEventListener("submit", function (e) {
    var form = e.target;
    var msg = form.getAttribute("data-confirm");
    if (msg && !form.confirmed) {
      e.preventDefault();
      askConfirm(msg, form.getAttribute("data-confirm-ok") || "Lanjutkan", function () {
        form.confirmed = true;
        form.requestSubmit(e.submitter);
      });
      return;
    }
    if (form.method === "get") return; // a filter: the button must work again after Back
    // Prevent double submits
    setTimeout(function () {
      form.querySelectorAll("button:not([type=button])").forEach(function (b) { b.disabled = true; });
    }, 0);
    if (e.submitter && e.submitter.hasAttribute("data-chat")) {
      e.preventDefault();
      submitThenChat(form);
    }
  });

  // Saves the new status, then opens the chat that fits it. The tab is opened
  // before the request, because browsers block window.open() after waiting, and
  // it is closed again when the status could not be saved. When the tab itself
  // is blocked, the reloaded page still offers the chat button.
  function submitThenChat(form) {
    var tab = window.open("", "_blank");
    var next = "";
    fetch(form.action, { method: "POST", body: new URLSearchParams(new FormData(form)) })
      .then(function (res) {
        if (res.redirected) next = res.url;
        if (new URL(res.url).searchParams.get("ok") !== "status") return "";
        return res.text();
      })
      .then(function (html) {
        var link = new DOMParser().parseFromString(html, "text/html").getElementById("chat-link");
        if (!tab) return;
        if (!link) return tab.close();
        tab.opener = null;
        tab.location.href = link.href;
      })
      .catch(function () { if (tab) tab.close(); })
      .then(function () {
        if (next) location.href = next;
        else location.reload(); // no answer: show what the server really has
      });
  }

  // Confirmation dialog in the panel's own style. Cancel has the first focus,
  // so a stray Enter never deletes anything.
  function askConfirm(msg, okLabel, onOk) {
    var dlg = document.createElement("dialog");
    if (!dlg.showModal || !HTMLFormElement.prototype.requestSubmit) { // old browsers
      if (window.confirm(msg)) onOk();
      return;
    }
    dlg.className = "dialog";
    var text = document.createElement("p");
    text.id = "dialog-text";
    text.textContent = msg;
    dlg.setAttribute("aria-labelledby", text.id);
    var actions = document.createElement("div");
    actions.className = "dialog__actions";
    var button = function (label, cls, fn) {
      var b = document.createElement("button");
      b.type = "button";
      b.className = "btn " + cls;
      b.textContent = label;
      b.addEventListener("click", fn);
      actions.appendChild(b);
    };
    button("Kembali", "btn--ghost", function () { dlg.close(); });
    button(okLabel, "btn--danger-solid", function () { dlg.close(); onOk(); });
    dlg.addEventListener("close", function () { dlg.remove(); });
    dlg.addEventListener("click", function (e) { if (e.target === dlg) dlg.close(); });
    dlg.append(text, actions);
    document.body.appendChild(dlg);
    dlg.showModal();
  }

  // Tabs are links, so choosing one reloads the page. Keep the page and the tab
  // strip where they were, then slide the chosen tab to the middle.
  document.querySelectorAll(".tabs").forEach(function (tabs) {
    var key = "tabs:" + location.pathname;
    try {
      var saved = JSON.parse(sessionStorage.getItem(key));
      sessionStorage.removeItem(key);
      if (saved) {
        tabs.scrollLeft = saved.x;
        window.scrollTo(0, saved.y);
      }
    } catch (err) { /* storage blocked: only the sliding below */ }
    tabs.addEventListener("click", function (e) {
      if (!e.target.closest("a")) return;
      try {
        sessionStorage.setItem(key, JSON.stringify({ x: tabs.scrollLeft, y: window.scrollY }));
      } catch (err) { /* same */ }
    });
    var active = tabs.querySelector(".active");
    if (!active) return;
    var a = active.getBoundingClientRect(), t = tabs.getBoundingClientRect();
    tabs.scrollTo({
      left: tabs.scrollLeft + a.left - t.left - (t.width - a.width) / 2,
      behavior: saved && !matchMedia("(prefers-reduced-motion: reduce)").matches ? "smooth" : "auto",
    });
  });

  // Quick answers: <button data-fill="#input" data-value="..."> fills the input.
  document.querySelectorAll("[data-fill]").forEach(function (b) {
    var input = document.querySelector(b.getAttribute("data-fill"));
    var sync = function () { b.setAttribute("aria-pressed", String(input.value === b.getAttribute("data-value"))); };
    b.addEventListener("click", function () {
      input.value = b.getAttribute("data-value");
      input.dispatchEvent(new Event("input"));
    });
    input.addEventListener("input", sync);
    sync();
  });

  // Filters apply as soon as a choice changes.
  document.querySelectorAll("form[data-autosubmit]").forEach(function (form) {
    form.addEventListener("change", function (e) {
      if (e.target.tagName === "SELECT") form.submit();
    });
  });

  // Result messages stay in view while scrolling, so they can be closed.
  document.querySelectorAll(".alert--flash").forEach(function (el) {
    var b = document.createElement("button");
    b.type = "button";
    b.className = "alert__close";
    b.textContent = "Tutup";
    b.addEventListener("click", function () { el.remove(); });
    el.appendChild(b);
  });

  // ── Variant rows ──────────────────────────────────────────────────────
  var list = document.getElementById("variants");
  var tpl = document.getElementById("variant-template");
  if (!list || !tpl) return;

  function addRow(color, size, stock) {
    var row = tpl.content.firstElementChild.cloneNode(true);
    row.querySelector('[name="v_color"]').value = color || "";
    row.querySelector('[name="v_size"]').value = size || "";
    row.querySelector('[name="v_stock"]').value = stock == null ? "0" : stock;
    list.appendChild(row);
    updateTotal();
    return row;
  }

  function updateTotal() {
    var total = 0;
    list.querySelectorAll('[name="v_stock"]').forEach(function (i) {
      total += parseInt(i.value, 10) || 0;
    });
    var el = document.getElementById("stock-total");
    if (el) el.textContent = "Total stok: " + total;
  }

  list.addEventListener("click", function (e) {
    var btn = e.target.closest("[data-remove-row]");
    if (!btn) return;
    var rows = list.querySelectorAll(".variant-row");
    var row = btn.closest(".variant-row");
    if (rows.length === 1) {
      // Keep one row: clear it instead.
      row.querySelectorAll("input:not([type=hidden])").forEach(function (i) { i.value = ""; });
      row.querySelector('[name="v_stock"]').value = "0";
    } else {
      row.remove();
    }
    updateTotal();
  });
  list.addEventListener("input", updateTotal);

  document.getElementById("add-variant").addEventListener("click", function () {
    addRow().querySelector('[name="v_color"]').focus();
  });

  document.querySelectorAll("[data-preset]").forEach(function (b) {
    b.addEventListener("click", function () {
      document.getElementById("gen-sizes").value = b.getAttribute("data-preset").split(",").join(", ");
    });
  });

  function split(id) {
    var parts = document.getElementById(id).value.split(",").map(function (s) { return s.trim(); }).filter(Boolean);
    return parts.length ? parts : [""];
  }

  document.getElementById("gen-run").addEventListener("click", function () {
    var colors = split("gen-colors");
    var sizes = split("gen-sizes");
    var stock = parseInt(document.getElementById("gen-stock").value, 10) || 0;
    var existing = {};
    list.querySelectorAll(".variant-row").forEach(function (r) {
      var c = r.querySelector('[name="v_color"]').value.trim().toLowerCase();
      var s = r.querySelector('[name="v_size"]').value.trim().toLowerCase();
      existing[c + "|" + s] = r;
    });
    // Drop the single empty starter row.
    var blank = existing["|"];
    if (blank && !blank.querySelector('[name="v_id"]').value) blank.remove();

    var added = 0;
    colors.forEach(function (c) {
      sizes.forEach(function (s) {
        if (existing[c.toLowerCase() + "|" + s.toLowerCase()] && !(c === "" && s === "")) return;
        addRow(c, s, stock);
        added++;
      });
    });
    if (!list.querySelector(".variant-row")) addRow();
    updateTotal();
    document.getElementById("gen-result").textContent =
      added + " varian ditambahkan. Jangan lupa klik Simpan produk.";
  });

  // Photo preview
  var input = document.getElementById("photo-input");
  var preview = document.getElementById("photo-preview");
  if (input && preview) {
    input.addEventListener("change", function () {
      var f = input.files && input.files[0];
      if (!f) return;
      if (f.size > 10 * 1024 * 1024) {
        alert("Foto terlalu besar (maks. 10 MB).");
        input.value = "";
        return;
      }
      var name = document.getElementById("photo-name");
      if (name) name.textContent = f.name;
      var img = document.createElement("img");
      img.alt = "Pratinjau foto";
      img.src = URL.createObjectURL(f);
      preview.replaceChildren(img);
    });
  }

  updateTotal();
})();

// ── Form produk: kategori ikut jenis, petunjuk brand baru ───────────────────
(function () {
  var type = document.getElementById("type-select");
  var cat = document.getElementById("category-select");
  if (type && cat) {
    var syncCategories = function () {
      var groups = cat.querySelectorAll("optgroup");
      var firstMatch = null;
      groups.forEach(function (g) {
        var match = g.getAttribute("data-type") === type.value;
        g.disabled = !match;
        g.hidden = !match;
        if (match && !firstMatch) firstMatch = g.querySelector("option");
      });
      var selected = cat.options[cat.selectedIndex];
      if (!selected || selected.parentNode.disabled) {
        if (firstMatch) firstMatch.selected = true;
      }
    };
    // Without a photo, the preview shows the emoji of the chosen category.
    var syncEmoji = function () {
      var span = document.querySelector("#photo-preview > span");
      var o = cat.options[cat.selectedIndex];
      if (span && o) span.textContent = o.getAttribute("data-emoji") || "🛍️";
    };
    type.addEventListener("change", function () { syncCategories(); syncEmoji(); });
    cat.addEventListener("change", syncEmoji);
    syncCategories();
    var shown = document.querySelector("#photo-preview > span");
    if (shown && !shown.textContent.trim()) syncEmoji();
  }

  // Brand: kotak isian dengan daftar saran tepat di bawahnya (bukan <datalist>,
  // yang posisinya diatur browser). Nama yang belum ada boleh diketik.
  var brand = document.getElementById("brand-input");
  var hint = document.getElementById("brand-hint");
  var list = document.getElementById("brand-list");
  if (brand && hint && list) {
    var original = hint.textContent;
    var items = Array.prototype.slice.call(list.querySelectorAll("li[data-name]"));
    var norm = function (v) { return v.replace(/\s+/g, " ").trim().toLowerCase(); };
    var active = -1;
    items.forEach(function (li, i) { li.id = "brand-opt-" + i; });

    var visible = function () {
      return Array.prototype.filter.call(list.children, function (li) { return !li.hidden; });
    };
    var setActive = function (i) {
      var shown = visible();
      active = i >= 0 && shown.length ? i % shown.length : -1;
      items.forEach(function (li) { li.setAttribute("aria-selected", "false"); });
      if (active >= 0) {
        shown[active].setAttribute("aria-selected", "true");
        brand.setAttribute("aria-activedescendant", shown[active].id);
        shown[active].scrollIntoView({ block: "nearest" });
      } else {
        brand.removeAttribute("aria-activedescendant");
      }
    };
    var open = function () {
      var q = norm(brand.value);
      // Nama yang sudah persis cocok: tampilkan semua, supaya mudah ganti.
      var exact = items.some(function (li) { return norm(li.dataset.name) === q; });
      var filter = q && !exact;
      // Yang diawali ketikan tampil lebih dulu ("ra" → Rabbani, lalu Nibras).
      var rank = function (li) { return filter && norm(li.dataset.name).indexOf(q) !== 0 ? 1 : 0; };
      items.forEach(function (li) {
        li.hidden = filter && norm(li.dataset.name).indexOf(q) === -1;
      });
      items.slice().sort(function (a, b) {
        return rank(a) - rank(b) || items.indexOf(a) - items.indexOf(b);
      }).forEach(function (li) { list.appendChild(li); });
      var any = visible().length > 0;
      list.hidden = !any;
      brand.setAttribute("aria-expanded", String(any));
      setActive(-1);
      if (any) keepInView();
    };
    // Di HP keyboard dan menu bawah bisa menutupi daftar: geser halaman
    // secukupnya supaya daftar terlihat utuh.
    var keepInView = function () {
      setTimeout(function () {
        if (list.hidden) return;
        var vh = window.visualViewport ? window.visualViewport.height : window.innerHeight;
        var nav = document.querySelector(".nav");
        var navH = nav && getComputedStyle(nav).position === "fixed" ? nav.offsetHeight : 0;
        var bottom = list.getBoundingClientRect().bottom + 8;
        var room = vh - navH;
        if (bottom > room) {
          var top = brand.getBoundingClientRect().top - 12;
          window.scrollBy({ top: Math.min(bottom - room, top), behavior: "smooth" });
        }
      }, 300); // tunggu keyboard HP selesai muncul
    };
    var close = function () {
      list.hidden = true;
      brand.setAttribute("aria-expanded", "false");
      brand.removeAttribute("aria-activedescendant");
      active = -1;
    };
    var syncHint = function () {
      var v = brand.value.replace(/\s+/g, " ").trim();
      var isNew = v !== "" && !items.some(function (li) { return norm(li.dataset.name) === v.toLowerCase(); });
      hint.textContent = isNew ? hint.getAttribute("data-new").replace("%s", v) : original;
      hint.classList.toggle("is-new", isNew);
    };
    var choose = function (li) {
      brand.value = li.dataset.name;
      syncHint();
      close();
    };

    brand.addEventListener("input", function () { syncHint(); open(); });
    brand.addEventListener("focus", open);
    brand.addEventListener("click", function () { if (list.hidden) open(); });
    brand.addEventListener("blur", close);
    brand.addEventListener("keydown", function (e) {
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        if (list.hidden) open();
        var n = visible().length;
        if (e.key === "ArrowDown") setActive(active + 1);
        else setActive(active <= 0 ? n - 1 : active - 1);
      } else if (e.key === "Enter" && !list.hidden && active >= 0) {
        e.preventDefault(); // pilih brand, jangan kirim form
        choose(visible()[active]);
      } else if (e.key === "Escape" && !list.hidden) {
        e.preventDefault();
        close();
      }
    });
    // mousedown, bukan click: supaya kotak isian tidak kehilangan fokus dulu.
    list.addEventListener("mousedown", function (e) {
      var li = e.target.closest("li[data-name]");
      e.preventDefault();
      if (li) choose(li);
    });
    syncHint();
  }
})();
