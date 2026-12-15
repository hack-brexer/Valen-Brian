/* Forja · panel de administración
 *
 * IMPORTANTE: este acceso es solo una barrera de demostración.
 * La web es estática, así que cualquiera que lea este archivo ve la contraseña.
 * Para proteger el panel de verdad hace falta un servidor con login real.
 */
const ADMIN_DEMO_PASSWORD = "forja-demo-7319"; // cámbiala aquí

const STORAGE_KEY = "forja-catalogo-papeleo";
const SESSION_KEY = "forja-admin";

/* ---------- Utilidades ---------- */
const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const num = (v) => parseFloat(String(v).replace(",", ".")) || 0;
const fmt = (n, d = 2) => n.toLocaleString("es-ES", { minimumFractionDigits: 0, maximumFractionDigits: d });
const eur = (n) => n.toLocaleString("es-ES", { style: "currency", currency: "EUR" });

/* Fechas: sábados, domingos y festivos son inhábiles (Ley 39/2015).
 * Los festivos nacionales, autonómicos y locales no se tienen en cuenta: por eso el resultado es orientativo. */
const parseDate = (s) => { const [y, m, d] = String(s).split("-").map(Number); return y ? new Date(y, m - 1, d) : null; };
const isWeekend = (d) => d.getDay() === 0 || d.getDay() === 6;
const fdate = (d) => d.toLocaleDateString("es-ES", { weekday: "long", day: "numeric", month: "long", year: "numeric" });
const today0 = () => { const t = new Date(); return new Date(t.getFullYear(), t.getMonth(), t.getDate()); };
function addBusinessDays(d, n) {
  const r = new Date(d);
  while (n > 0) { r.setDate(r.getDate() + 1); if (!isWeekend(r)) n--; }
  return r;
}
function addMonths(d, n) { // "de fecha a fecha"; si ese día no existe, último día del mes
  const r = new Date(d.getFullYear(), d.getMonth() + n, 1);
  r.setDate(Math.min(d.getDate(), new Date(r.getFullYear(), r.getMonth() + 1, 0).getDate()));
  return r;
}
const nextBusinessDay = (d) => { const r = new Date(d); while (isWeekend(r)) r.setDate(r.getDate() + 1); return r; };
function daysLeft(d) {
  const n = Math.round((d - today0()) / 864e5);
  return n < 0 ? `venció hace ${-n} días` : n === 0 ? "vence hoy" : `quedan ${n} días`;
}

/* ---------- Plantillas de la fábrica ----------
 * Herramientas de papeleo que funcionan de verdad, sin servidor.
 * "demand" es un índice orientativo de demanda en internet (0–100), no un dato medido.
 */
const TEMPLATES = [
  {
    id: "plazos", name: "Calculadora de plazos", icon: "◷", cat: "Notificaciones", demand: 84,
    fields: [
      { id: "d", label: "Fecha en que recibiste la carta", type: "date", value: new Date().toISOString().slice(0, 10) },
      { id: "p", label: "Plazo que indica la carta", type: "select", value: "10h",
        options: [["10h", "10 días hábiles"], ["15h", "15 días hábiles"], ["20h", "20 días hábiles"], ["1m", "1 mes"], ["3m", "3 meses"]] },
    ],
    compute: ({ d, p }) => {
      const start = parseDate(d);
      if (!start) return "Elige una fecha";
      const end = p.endsWith("h") ? addBusinessDays(start, parseInt(p)) : nextBusinessDay(addMonths(start, parseInt(p)));
      return `Último día: ${fdate(end)}<small>${daysLeft(end)} · Sin contar festivos: compruébalo en el calendario de tu comunidad.</small>`;
    },
  },
  {
    id: "factura", name: "Calculadora de factura", icon: "€", cat: "Autónomos", demand: 78,
    fields: [
      { id: "b", label: "Base imponible (€)", value: 1000 },
      { id: "i", label: "IVA", type: "select", value: "21", options: [["21", "21% general"], ["10", "10% reducido"], ["4", "4% superreducido"], ["0", "Exento"]] },
      { id: "r", label: "Retención IRPF", type: "select", value: "15", options: [["15", "15% general"], ["7", "7% nuevos autónomos"], ["0", "Sin retención"]] },
    ],
    compute: ({ b, i, r }) => {
      const base = num(b), iva = base * num(i) / 100, ret = base * num(r) / 100;
      return `Total a cobrar: ${eur(base + iva - ret)}<small>Base ${eur(base)} + IVA ${eur(iva)} − IRPF ${eur(ret)}</small>`;
    },
  },
  {
    id: "alquiler", name: "Subida del alquiler", icon: "⌂", cat: "Alquiler", demand: 74,
    fields: [
      { id: "a", label: "Renta actual (€/mes)", value: 800 },
      { id: "n", label: "Nueva renta que te piden (€/mes)", value: 850 },
      { id: "x", label: "Índice de actualización aplicable (%)", value: 2 },
    ],
    compute: ({ a, n, x }) => {
      const act = num(a), nueva = num(n), max = act * (1 + num(x) / 100);
      if (!act) return "Introduce la renta actual";
      const pct = (nueva / act - 1) * 100;
      return nueva > max
        ? `Te suben un ${fmt(pct, 1)}%: ${eur(nueva - max)} al mes por encima del índice<small>${eur((nueva - max) * 12)} de más al año. Consulta el índice oficial vigente para tu contrato.</small>`
        : `Te suben un ${fmt(pct, 1)}%: dentro del índice indicado<small>Consulta el índice oficial vigente para tu contrato.</small>`;
    },
  },
  {
    id: "recargo", name: "Recargo de Hacienda", icon: "%", cat: "Hacienda", demand: 70,
    fields: [
      { id: "c", label: "Importe que debías pagar (€)", value: 500 },
      { id: "m", label: "Meses completos de retraso", value: 2 },
    ],
    compute: ({ c, m }) => {
      const meses = Math.max(0, Math.floor(num(m)));
      const pct = meses >= 12 ? 15 : 1 + meses;
      return `Recargo: ${eur(num(c) * pct / 100)} (${pct}%)<small>Si pagas por tu cuenta, sin requerimiento: 1% + 1% por mes completo; desde 12 meses, 15% más intereses de demora.</small>`;
    },
  },
  {
    id: "fianza", name: "Carta para reclamar la fianza", icon: "✉", cat: "Alquiler", demand: 66,
    fields: [
      { id: "n", label: "Tu nombre", type: "text", value: "Nombre Apellido" },
      { id: "v", label: "Dirección de la vivienda", type: "text", value: "Calle Ejemplo 1, 2ºA, Madrid" },
      { id: "d", label: "Fecha en que entregaste las llaves", type: "date", value: new Date().toISOString().slice(0, 10) },
      { id: "f", label: "Importe de la fianza (€)", value: 800 },
    ],
    compute: ({ n, v, d, f }) => {
      const llaves = parseDate(d);
      if (!llaves) return "Elige la fecha de entrega de llaves";
      const limite = addMonths(llaves, 1);
      const fl = (x) => x.toLocaleDateString("es-ES", { day: "numeric", month: "long", year: "numeric" });
      return `<span class="letter">Estimado/a arrendador/a:

Le escribo como inquilino/a de la vivienda situada en ${esc(v)}. El ${fl(llaves)} le entregué las llaves al finalizar el contrato de arrendamiento.

Conforme al artículo 36.4 de la Ley de Arrendamientos Urbanos, la fianza debe devolverse en el plazo de un mes desde la entrega de las llaves, es decir, antes del ${fl(limite)}. Pasado ese plazo, la cantidad pendiente devenga el interés legal.

Por ello le solicito la devolución de la fianza de ${eur(num(f))}, o, en su caso, una relación detallada y justificada de los importes que pretenda descontar.

Atentamente,
${esc(n)}</span><small>Plazo de devolución: ${daysLeft(limite)}. Envíala por burofax o un medio que deje constancia.</small>`;
    },
  },
  {
    id: "herencia", name: "Plazos de una herencia", icon: "❖", cat: "Herencias", demand: 58,
    fields: [{ id: "d", label: "Fecha de fallecimiento", type: "date", value: new Date().toISOString().slice(0, 10) }],
    compute: ({ d }) => {
      const f = parseDate(d);
      if (!f) return "Elige una fecha";
      const cert = addBusinessDays(f, 15), six = addMonths(f, 6), year = addMonths(f, 12);
      const fl = (x) => x.toLocaleDateString("es-ES", { day: "numeric", month: "long", year: "numeric" });
      return `<span class="list">
• Certificado de últimas voluntades: se puede pedir desde el ${fl(cert)}
• Impuesto de sucesiones: hasta el ${fl(six)} (${daysLeft(six)})
• Plusvalía municipal: hasta el ${fl(six)}, prorrogable hasta el ${fl(year)} si lo pides a tiempo</span><small>Plazos generales; confirma los de tu comunidad y ayuntamiento.</small>`;
    },
  },
];

/* Muy buscadas, pero necesitan un servidor, datos oficiales actualizados o IA */
const EXTERNAL = [
  { id: "cita", name: "Cita previa", icon: "☎", cat: "Administración", demand: 100, why: "Requiere conectar con cada administración" },
  { id: "renta", name: "Simulador de la renta", icon: "▤", cat: "Hacienda", demand: 96, why: "Requiere las reglas completas del IRPF de cada año" },
  { id: "cartas", name: "Leer una carta con foto", icon: "⎙", cat: "Notificaciones", demand: 90, why: "Requiere reconocimiento de texto e IA en un servidor" },
  { id: "ayudas", name: "Buscador de ayudas", icon: "★", cat: "Ayudas", demand: 88, why: "Requiere una base de datos de ayudas actualizada" },
  { id: "sucesiones", name: "Impuesto de sucesiones", icon: "⚖", cat: "Herencias", demand: 80, why: "Requiere las tablas de cada comunidad autónoma" },
  { id: "plusvalia", name: "Plusvalía municipal", icon: "▦", cat: "Herencias", demand: 62, why: "Requiere coeficientes y datos del catastro" },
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
    { uid: 1, tpl: "plazos", name: "Calculadora de plazos", status: "activo", created: today },
    { uid: 2, tpl: "factura", name: "Calculadora de factura", status: "activo", created: today },
    { uid: 3, tpl: "fianza", name: "Carta para reclamar la fianza", status: "borrador", created: today },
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
  $("#kpi-cobertura-label").textContent = `Cobertura del top ${ALL.length}`;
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
