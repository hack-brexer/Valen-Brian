/* Forja · panel de administración
 *
 * IMPORTANTE: este acceso es solo una barrera de demostración.
 * La web es estática, así que cualquiera que lea este archivo ve la contraseña.
 * Para proteger el panel de verdad hace falta un servidor con login real.
 */
const ADMIN_DEMO_PASSWORD = "forja-demo-7319"; // cámbiala aquí

const STORAGE_KEY = "forja-catalogo";
const SESSION_KEY = "forja-admin";

/* ---------- Utilidades ---------- */
const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const num = (v) => parseFloat(String(v).replace(",", ".")) || 0;
const fmt = (n, d = 2) => n.toLocaleString("es-ES", { minimumFractionDigits: 0, maximumFractionDigits: d });
const eur = (n) => n.toLocaleString("es-ES", { style: "currency", currency: "EUR" });

/* ---------- Plantillas de la fábrica ----------
 * Cada plantilla es una herramienta que funciona de verdad.
 * "demand" es el índice orientativo de demanda en internet (0–100).
 */
const TEMPLATES = [
  {
    id: "porcentajes", name: "Calculadora de porcentajes", icon: "%", cat: "Calculadoras", demand: 90,
    fields: [
      { id: "p", label: "Porcentaje (%)", value: 15 },
      { id: "v", label: "De la cantidad", value: 200 },
    ],
    compute: ({ p, v }) => `${fmt(num(p))}% de ${fmt(num(v))} = ${fmt((num(p) / 100) * num(v))}`,
  },
  {
    id: "unidades", name: "Conversor de unidades", icon: "⇄", cat: "Conversores", demand: 86,
    fields: [
      { id: "v", label: "Valor", value: 10 },
      { id: "t", label: "Conversión", type: "select", value: "km-mi",
        options: [["km-mi", "Kilómetros → millas"], ["kg-lb", "Kilos → libras"], ["c-f", "°C → °F"], ["m-ft", "Metros → pies"], ["l-gal", "Litros → galones"]] },
    ],
    compute: ({ v, t }) => {
      const x = num(v);
      const r = { "km-mi": [x * 0.621371, "mi"], "kg-lb": [x * 2.20462, "lb"], "c-f": [x * 9 / 5 + 32, "°F"], "m-ft": [x * 3.28084, "ft"], "l-gal": [x * 0.264172, "gal"] }[t];
      return `${fmt(r[0])} ${r[1]}`;
    },
  },
  {
    id: "imc", name: "Calculadora de IMC", icon: "♥", cat: "Salud", demand: 76,
    fields: [
      { id: "kg", label: "Peso (kg)", value: 70 },
      { id: "cm", label: "Altura (cm)", value: 175 },
    ],
    compute: ({ kg, cm }) => {
      const m = num(cm) / 100;
      if (!m) return "Introduce la altura";
      const imc = num(kg) / (m * m);
      const c = imc < 18.5 ? "Bajo peso" : imc < 25 ? "Peso normal" : imc < 30 ? "Sobrepeso" : "Obesidad";
      return `IMC ${fmt(imc, 1)}<small>${c} (referencia OMS)</small>`;
    },
  },
  {
    id: "hipoteca", name: "Calculadora de hipoteca", icon: "⌂", cat: "Finanzas", demand: 72,
    fields: [
      { id: "c", label: "Capital (€)", value: 150000 },
      { id: "i", label: "Interés anual (%)", value: 3 },
      { id: "a", label: "Años", value: 25 },
    ],
    compute: ({ c, i, a }) => {
      const P = num(c), n = num(a) * 12, r = num(i) / 100 / 12;
      if (!n) return "Introduce los años";
      const cuota = r ? (P * r) / (1 - Math.pow(1 + r, -n)) : P / n;
      return `${eur(cuota)} al mes<small>Intereses totales: ${eur(cuota * n - P)}</small>`;
    },
  },
  {
    id: "palabras", name: "Contador de palabras", icon: "¶", cat: "Texto", demand: 68,
    fields: [{ id: "t", label: "Texto", type: "textarea", value: "Escribe o pega aquí tu texto para contarlo." }],
    compute: ({ t }) => {
      const w = t.trim() ? t.trim().split(/\s+/).length : 0;
      return `${w} palabras · ${t.length} caracteres<small>Lectura aprox. ${Math.max(1, Math.round(w / 200))} min</small>`;
    },
  },
  {
    id: "contrasenas", name: "Generador de contraseñas", icon: "✱", cat: "Seguridad", demand: 64,
    fields: [
      { id: "n", label: "Longitud", value: 16 },
      { id: "s", label: "Símbolos", type: "select", value: "si", options: [["si", "Incluir"], ["no", "Sin símbolos"]] },
    ],
    compute: ({ n, s }) => {
      const len = Math.min(64, Math.max(4, Math.round(num(n))));
      const chars = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789" + (s === "si" ? "!@#$%&*?-_" : "");
      const rnd = crypto.getRandomValues(new Uint32Array(len));
      const pw = [...rnd].map((x) => chars[x % chars.length]).join("");
      return `<code>${esc(pw)}</code><small>Cambia un valor para generar otra</small>`;
    },
  },
  {
    id: "edad", name: "Calculadora de edad", icon: "◷", cat: "Calculadoras", demand: 56,
    fields: [{ id: "d", label: "Fecha de nacimiento", type: "date", value: "2000-01-01" }],
    compute: ({ d }) => {
      const b = new Date(d), now = new Date();
      if (isNaN(b)) return "Elige una fecha";
      let y = now.getFullYear() - b.getFullYear();
      if (now < new Date(now.getFullYear(), b.getMonth(), b.getDate())) y--;
      return `${y} años<small>${fmt(Math.floor((now - b) / 864e5), 0)} días vividos</small>`;
    },
  },
  {
    id: "iva", name: "Calculadora de IVA", icon: "€", cat: "Finanzas", demand: 52,
    fields: [
      { id: "v", label: "Importe (€)", value: 100 },
      { id: "t", label: "Tipo", type: "select", value: "21", options: [["21", "General 21%"], ["10", "Reducido 10%"], ["4", "Superreducido 4%"]] },
      { id: "m", label: "Operación", type: "select", value: "add", options: [["add", "Añadir IVA"], ["sub", "Quitar IVA"]] },
    ],
    compute: ({ v, t, m }) => {
      const x = num(v), k = num(t) / 100;
      const base = m === "add" ? x : x / (1 + k);
      return `${eur(m === "add" ? x * (1 + k) : base)}<small>Base ${eur(base)} · IVA ${eur(base * k)}</small>`;
    },
  },
  {
    id: "propinas", name: "Calculadora de propinas", icon: "☕", cat: "Calculadoras", demand: 44,
    fields: [
      { id: "c", label: "Cuenta (€)", value: 60 },
      { id: "p", label: "Propina (%)", value: 10 },
      { id: "n", label: "Personas", value: 3 },
    ],
    compute: ({ c, p, n }) => {
      const total = num(c) * (1 + num(p) / 100), per = Math.max(1, Math.round(num(n)));
      return `${eur(total / per)} por persona<small>Total ${eur(total)}</small>`;
    },
  },
];

/* Muy buscadas pero necesitan un servicio externo (no se pueden fabricar solo con la web estática) */
const EXTERNAL = [
  { id: "pdf", name: "Conversor de PDF", icon: "⎙", cat: "Documentos", demand: 100, why: "Requiere procesar archivos en un servidor" },
  { id: "divisas", name: "Conversor de divisas", icon: "$", cat: "Finanzas", demand: 96, why: "Requiere una API de tipos de cambio" },
  { id: "qr", name: "Generador de códigos QR", icon: "▦", cat: "Generadores", demand: 82, why: "Requiere una librería de QR" },
  { id: "imagenes", name: "Compresor de imágenes", icon: "▣", cat: "Archivos", demand: 62, why: "Requiere procesamiento de imágenes" },
];

const ALL = [...TEMPLATES, ...EXTERNAL].sort((a, b) => b.demand - a.demand);

/* ---------- Catálogo (se guarda en este navegador) ---------- */
function loadCatalog() {
  try {
    const saved = JSON.parse(localStorage.getItem(STORAGE_KEY));
    if (Array.isArray(saved)) return saved;
  } catch {}
  const today = new Date().toISOString().slice(0, 10);
  return [
    { uid: 1, tpl: "porcentajes", name: "Calculadora de porcentajes", status: "activo", created: today },
    { uid: 2, tpl: "iva", name: "Calculadora de IVA", status: "activo", created: today },
    { uid: 3, tpl: "palabras", name: "Contador de palabras", status: "borrador", created: today },
  ];
}
let catalog = loadCatalog();
const saveCatalog = () => localStorage.setItem(STORAGE_KEY, JSON.stringify(catalog));
const offered = () => new Set(catalog.map((s) => s.tpl));

/* ---------- Acceso ---------- */
function showApp() {
  $("#login").hidden = true;
  $("#app").hidden = false;
  renderAll();
  route();
}
$("#login-form").addEventListener("submit", (e) => {
  e.preventDefault();
  if ($("#login-pass").value === ADMIN_DEMO_PASSWORD) {
    sessionStorage.setItem(SESSION_KEY, "1");
    showApp();
  } else {
    $("#login-error").hidden = false;
  }
});
$("#logout").addEventListener("click", () => {
  sessionStorage.removeItem(SESSION_KEY);
  location.hash = "";
  location.reload();
});

/* ---------- Navegación ---------- */
const VIEWS = ["resumen", "fabrica", "comparativa", "catalogo"];
function route() {
  const v = VIEWS.includes(location.hash.slice(1)) ? location.hash.slice(1) : "resumen";
  VIEWS.forEach((name) => ($(`#view-${name}`).hidden = name !== v));
  $$(".side-nav a").forEach((a) => a.classList.toggle("active", a.dataset.view === v));
  if (v === "comparativa") renderChart();
}
window.addEventListener("hashchange", route);

/* ---------- Resumen ---------- */
function renderSummary() {
  const have = offered();
  $("#kpi-activos").textContent = catalog.filter((s) => s.status === "activo").length;
  $("#kpi-borradores").textContent = catalog.filter((s) => s.status === "borrador").length;
  $("#kpi-cobertura").textContent = Math.round((ALL.filter((t) => have.has(t.id)).length / ALL.length) * 100) + "%";

  const gaps = ALL.filter((t) => !have.has(t.id));
  const next = gaps.find((t) => TEMPLATES.includes(t));
  $("#kpi-oportunidad").textContent = next ? next.name : "¡Todo cubierto!";
  $("#kpi-oportunidad-note").textContent = next ? `Demanda ${next.demand}/100 · se puede fabricar ya` : "";

  $("#gaps").innerHTML = gaps.length
    ? gaps.map((t, i) => {
        const buildable = TEMPLATES.includes(t);
        return `<li>
          <span class="gap-rank">${i + 1}</span>
          <span class="gap-name">${esc(t.name)}<br><span class="gap-ext">${buildable ? t.cat : esc(t.why)}</span></span>
          <span class="gap-demand">Demanda ${t.demand}</span>
          ${buildable ? `<button class="btn btn-ghost" data-build="${t.id}">Fabricar</button>` : ""}
        </li>`;
      }).join("")
    : `<li class="muted">Tu web ya ofrece todas las herramientas de la lista.</li>`;
}
$("#gaps").addEventListener("click", (e) => {
  const id = e.target.dataset.build;
  if (id) { location.hash = "fabrica"; selectTemplate(id); }
});

/* ---------- Fábrica ---------- */
let current = null;

function renderTemplates() {
  const have = offered();
  $("#templates").innerHTML = ALL.map((t) => {
    const ext = !TEMPLATES.includes(t);
    return `<button type="button" class="tpl ${ext ? "disabled" : ""} ${current && current.id === t.id ? "selected" : ""}" data-tpl="${t.id}" ${ext ? `title="${esc(t.why)}"` : ""}>
      <span class="tpl-icon">${t.icon}</span>
      <span class="tpl-name">${esc(t.name)}</span>
      <span class="tpl-meta"><span>${ext ? "Necesita servicio externo" : t.cat}</span><span>${have.has(t.id) ? "✓ En la web" : "Demanda " + t.demand}</span></span>
    </button>`;
  }).join("");
}
$("#templates").addEventListener("click", (e) => {
  const b = e.target.closest(".tpl");
  if (b && !b.classList.contains("disabled")) selectTemplate(b.dataset.tpl);
});

function selectTemplate(id) {
  current = TEMPLATES.find((t) => t.id === id);
  if (!current) return;
  $("#builder-empty").hidden = true;
  $("#builder").hidden = false;
  $("#builder-ok").hidden = true;
  $("#builder-cat").textContent = current.cat;
  $("#builder-title").textContent = current.name;
  $("#builder-name").value = current.name;
  renderTool($("#preview-tool"), current);
  renderTemplates();
  $(".builder").scrollIntoView({ behavior: "smooth", block: "nearest" });
}

function renderTool(root, tpl) {
  root.innerHTML = tpl.fields.map((f) => {
    let input;
    if (f.type === "select") input = `<select data-f="${f.id}">${f.options.map(([v, l]) => `<option value="${v}" ${v === f.value ? "selected" : ""}>${l}</option>`).join("")}</select>`;
    else if (f.type === "textarea") input = `<textarea data-f="${f.id}" rows="3">${esc(f.value)}</textarea>`;
    else input = `<input data-f="${f.id}" type="${f.type || "number"}" value="${esc(f.value)}" ${f.type ? "" : 'step="any" inputmode="decimal"'}>`;
    return `<label class="field"><span>${f.label}</span>${input}</label>`;
  }).join("") + `<div class="tool-result" aria-live="polite"></div>`;
  const update = () => {
    const vals = Object.fromEntries($$("[data-f]", root).map((el) => [el.dataset.f, el.value]));
    $(".tool-result", root).innerHTML = tpl.compute(vals);
  };
  root.oninput = update;
  update();
}

$("#builder").addEventListener("submit", (e) => {
  e.preventDefault();
  if (!current) return;
  catalog.push({
    uid: Date.now(),
    tpl: current.id,
    name: $("#builder-name").value.trim() || current.name,
    status: $("#builder-status").value,
    created: new Date().toISOString().slice(0, 10),
  });
  saveCatalog();
  renderAll();
  $("#builder-ok").hidden = false;
});

/* ---------- Comparativa (gráfico de barras horizontal) ---------- */
let chartMode = "chart";

function renderChart() {
  const have = offered();
  const rows = ALL;
  const W = 600, rowH = 32, labelW = 190, valW = 36, top = 6;
  const plotW = W - labelW - valW;
  const H = top + rows.length * rowH + 22;
  const x = (v) => (v / 100) * plotW;

  const grid = [0, 25, 50, 75, 100].map((g) =>
    `<line x1="${labelW + x(g)}" x2="${labelW + x(g)}" y1="${top}" y2="${H - 22}" stroke="#e6e5ef" stroke-width="1"/>
     <text x="${labelW + x(g)}" y="${H - 6}" text-anchor="middle" font-size="11" fill="#6b6880">${g}</text>`).join("");

  const bars = rows.map((t, i) => {
    const y = top + i * rowH;
    const inWeb = have.has(t.id);
    const w = Math.max(4, x(t.demand));
    const bh = 18, by = y + (rowH - bh) / 2;
    // barra con extremo redondeado de 4px, anclada al eje
    const path = `M${labelW},${by} h${w - 4} a4,4 0 0 1 4,4 v${bh - 8} a4,4 0 0 1 -4,4 h${-(w - 4)} z`;
    return `<g class="bar-row" data-i="${i}">
      <rect x="0" y="${y}" width="${W}" height="${rowH}" fill="transparent"/>
      <text x="${labelW - 12}" y="${y + rowH / 2 + 4}" text-anchor="end" font-size="13" fill="#1e1b3a">${esc(t.name)}</text>
      <path class="bar" d="${path}" fill="${inWeb ? "#5b5bd6" : "#d4d3e0"}"/>
      <text x="${labelW + w + 8}" y="${y + rowH / 2 + 4}" font-size="12" fill="#6b6880">${t.demand}</text>
    </g>`;
  }).join("");

  $("#chart").innerHTML = `<svg viewBox="0 0 ${W} ${H}" role="img" aria-label="Índice de demanda de herramientas online">${grid}${bars}</svg>`;

  $("#chart-table").innerHTML = `<table class="table"><thead><tr><th>Herramienta</th><th>Categoría</th><th>Demanda</th><th>En tu web</th></tr></thead><tbody>${
    rows.map((t) => `<tr><td>${esc(t.name)}</td><td>${t.cat}</td><td>${t.demand}</td><td>${have.has(t.id) ? "Sí" : TEMPLATES.includes(t) ? "No · se puede fabricar" : "No · " + esc(t.why)}</td></tr>`).join("")
  }</tbody></table>`;

  $("#chart").hidden = chartMode !== "chart";
  $("#chart-table").hidden = chartMode !== "table";
}

const tip = $("#tooltip");
$("#chart").addEventListener("mousemove", (e) => {
  const g = e.target.closest(".bar-row");
  if (!g) { tip.hidden = true; return; }
  const t = ALL[g.dataset.i];
  const inWeb = offered().has(t.id);
  tip.innerHTML = `<strong>${esc(t.name)}</strong><br>Demanda ${t.demand}/100 · ${t.cat}<br>${inWeb ? "✓ Ya está en tu web" : TEMPLATES.includes(t) ? "Se puede fabricar ya" : esc(t.why)}`;
  tip.style.left = e.clientX + 14 + "px";
  tip.style.top = e.clientY + 14 + "px";
  tip.hidden = false;
});
$("#chart").addEventListener("mouseleave", () => (tip.hidden = true));

$$(".seg").forEach((b) => b.addEventListener("click", () => {
  chartMode = b.dataset.mode;
  $$(".seg").forEach((s) => s.classList.toggle("active", s === b));
  renderChart();
}));

/* ---------- Catálogo ---------- */
function renderCatalog() {
  $("#catalog-empty").hidden = catalog.length > 0;
  $("#catalog").innerHTML = catalog.map((s) => {
    const t = TEMPLATES.find((x) => x.id === s.tpl);
    return `<tr>
      <td><strong>${esc(s.name)}</strong></td>
      <td class="muted">${t ? esc(t.name) : "—"}</td>
      <td class="nowrap"><span class="status status-${s.status}">${s.status === "activo" ? "● Activo" : "○ Borrador"}</span></td>
      <td class="muted nowrap">${esc(s.created)}</td>
      <td class="actions">
        <button class="btn btn-ghost" data-toggle="${s.uid}">${s.status === "activo" ? "Pasar a borrador" : "Activar"}</button>
        <button class="link-btn danger" data-del="${s.uid}">Eliminar</button>
      </td>
    </tr>`;
  }).join("");
}
$("#catalog").addEventListener("click", (e) => {
  const tog = e.target.dataset.toggle, del = e.target.dataset.del;
  if (tog) {
    const s = catalog.find((x) => String(x.uid) === tog);
    s.status = s.status === "activo" ? "borrador" : "activo";
  } else if (del) {
    const s = catalog.find((x) => String(x.uid) === del);
    if (!confirm(`¿Eliminar "${s.name}" del catálogo?`)) return;
    catalog = catalog.filter((x) => x !== s);
  } else return;
  saveCatalog();
  renderAll();
});

/* ---------- Arranque ---------- */
function renderAll() {
  renderSummary();
  renderTemplates();
  renderCatalog();
  if (!$("#view-comparativa").hidden) renderChart();
}

if (sessionStorage.getItem(SESSION_KEY) === "1") showApp();
