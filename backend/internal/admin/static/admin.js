// Small progressive enhancements. Every page works without this file.
(function () {
  // Confirm before destructive submits: <form data-confirm="...">
  document.addEventListener("submit", function (e) {
    var form = e.target;
    var msg = form.getAttribute("data-confirm");
    if (msg && !window.confirm(msg)) {
      e.preventDefault();
      return;
    }
    // Prevent double submits
    var btn = form.querySelector("button:not([type=button])");
    if (btn) setTimeout(function () { btn.disabled = true; }, 0);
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
    alert(added + " varian ditambahkan. Jangan lupa klik Simpan.");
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
    type.addEventListener("change", syncCategories);
    syncCategories();
  }

  var brand = document.getElementById("brand-input");
  var hint = document.getElementById("brand-hint");
  var list = document.getElementById("brand-list");
  if (brand && hint && list) {
    var original = hint.textContent;
    var known = Array.prototype.map.call(list.options, function (o) {
      return o.value.trim().toLowerCase();
    });
    var syncHint = function () {
      var v = brand.value.replace(/\s+/g, " ").trim();
      var isNew = v !== "" && known.indexOf(v.toLowerCase()) === -1;
      hint.textContent = isNew ? hint.getAttribute("data-new").replace("%s", v) : original;
      hint.classList.toggle("is-new", isNew);
    };
    brand.addEventListener("input", syncHint);
    syncHint();
  }
})();
