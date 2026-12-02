// Variables used by Scriptable.
// These must be at the very top of the file. Do not edit.
// icon-color: blue; icon-glyph: phone;

// Llamadas: widget de Scriptable.
// Registro diario de llamadas guardado solo en este iPhone, con tendencia
// semanal y mensual. Usa las mismas reglas que contador-llamadas en la PC:
//   - el valor de un día se reemplaza (no se suma)
//   - "alza"/"baja" si el cambio supera ±5 %, si no "estable"
//   - semana = promedio de los últimos 7 días registrados vs. los 7 anteriores
//   - mes = promedio por día registrado vs. el mes registrado anterior
//
// Al tocar el widget se pide el total de hoy. Al abrirlo desde la app aparece
// un menú para corregir otros días, ver el widget, exportar e importar.

const ARCHIVO = "llamadas.json";
const UMBRAL = 5;          // % mínimo para hablar de alza o baja
const MAX = 100000;        // mismo tope que la app de la PC
const DIAS_GRAFICA = 14;
const MESES = ["ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"];

const C = {
  fondo: Color.dynamic(new Color("#ffffff"), new Color("#1c1c1e")),
  texto: Color.dynamic(new Color("#1d1d1f"), new Color("#ffffff")),
  texto2: Color.dynamic(new Color("#6e6e73"), new Color("#ebebf5", 0.6)),
  azul: Color.dynamic(new Color("#0071e3"), new Color("#0a84ff")),
  verde: Color.dynamic(new Color("#248a3d"), new Color("#30d158")),
  rojo: Color.dynamic(new Color("#d70015"), new Color("#ff453a")),
};
// La gráfica es una imagen fija: usa tonos que se leen en claro y en oscuro.
const BARRA = { alza: "#34c759", baja: "#ff3b30", otro: "#8e8e93" };

// ---------- almacenamiento (solo en este iPhone) ----------

const fm = FileManager.local();
const RUTA = fm.joinPath(fm.documentsDirectory(), ARCHIVO);
const RUTA_TMP = RUTA + ".tmp";

function cargar() {
  let ruta = RUTA;
  // si se cortó un guardado entre borrar y renombrar, el .tmp tiene lo último
  if (!fm.fileExists(ruta) && fm.fileExists(RUTA_TMP)) ruta = RUTA_TMP;
  if (!fm.fileExists(ruta)) return {};
  const txt = fm.readString(ruta);
  if (!txt || !txt.trim()) return {};
  let obj;
  try {
    obj = JSON.parse(txt);
  } catch (e) {
    throw new Error(`El archivo de datos está dañado (${e.message}).`);
  }
  return validar(obj);
}

// Escribe a un .tmp y luego lo pone en su sitio, para no dejar el archivo a medias.
function guardar(datos) {
  fm.writeString(RUTA_TMP, aJSON(datos));
  if (fm.fileExists(RUTA)) fm.remove(RUTA);
  fm.move(RUTA_TMP, RUTA);
}

function aJSON(datos) {
  const orden = {};
  for (const f of Object.keys(datos).sort()) orden[f] = datos[f];
  return JSON.stringify(orden, null, 2);
}

function validar(obj) {
  if (!obj || typeof obj !== "object" || Array.isArray(obj)) {
    throw new Error('El archivo no tiene el formato {"AAAA-MM-DD": número}.');
  }
  const limpio = {};
  for (const [f, n] of Object.entries(obj)) {
    if (!esFecha(f)) throw new Error(`Fecha inválida: ${f}`);
    if (!Number.isInteger(n) || n < 0 || n > MAX) throw new Error(`Cantidad inválida el ${f}: ${n}`);
    limpio[f] = n;
  }
  return limpio;
}

// ---------- fechas ----------

const pad = (n) => String(n).padStart(2, "0");
const fmt = (d) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
// a mediodía para que los cambios de horario no muevan el día
const haceDias = (hoy, n) => new Date(hoy.getFullYear(), hoy.getMonth(), hoy.getDate() - n, 12);

function aFecha(s) {
  const [y, m, d] = s.split("-").map(Number);
  return new Date(y, m - 1, d, 12);
}

function esFecha(s) {
  if (typeof s !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(s)) return false;
  const [y, m, d] = s.split("-").map(Number);
  const dt = new Date(y, m - 1, d);
  return dt.getFullYear() === y && dt.getMonth() === m - 1 && dt.getDate() === d;
}

const diaMes = (s) => { const d = aFecha(s); return `${d.getDate()} ${MESES[d.getMonth()]}`; };
const nombreMes = (clave) => { const [y, m] = clave.split("-").map(Number); return `${MESES[m - 1]} ${y}`; };

// ---------- estadísticas (equivalentes a calcular() en main.go) ----------

const redondear = (x) => Math.round(x * 100) / 100;

function cambio(actual, anterior) {
  if (anterior === 0) {
    return actual === 0 ? { pct: 0, tend: "estable" } : { pct: null, tend: "alza" }; // de 0 a algo
  }
  const pct = redondear((actual - anterior) / anterior * 100);
  return { pct, tend: pct > UMBRAL ? "alza" : pct < -UMBRAL ? "baja" : "estable" };
}

function calcular(datos, hoy) {
  const fechas = Object.keys(datos).sort();
  const meses = [];
  let total = 0;
  let mes = null;
  for (const f of fechas) {
    const clave = f.slice(0, 7);
    if (!mes || mes.mes !== clave) {
      mes = { mes: clave, total: 0, dias: 0 };
      meses.push(mes);
    }
    mes.total += datos[f];
    mes.dias++;
    total += datos[f];
  }
  meses.forEach((m, i) => {
    m.promedio = redondear(m.total / m.dias);
    if (i === 0) Object.assign(m, { pct: null, tend: "inicio" });
    else Object.assign(m, cambio(m.promedio, meses[i - 1].promedio));
  });

  // últimos 7 días (incluye hoy) vs. los 7 anteriores; promedio por día registrado
  const prom = (desde, hasta) => {
    let suma = 0, cnt = 0;
    for (let d = desde; d <= hasta; d++) {
      const f = fmt(haceDias(hoy, d));
      if (f in datos) { suma += datos[f]; cnt++; }
    }
    return cnt ? redondear(suma / cnt) : null;
  };
  const u7 = prom(0, 6), p7 = prom(7, 13);
  const semana = u7 !== null && p7 !== null
    ? { u7, p7, ...cambio(u7, p7) }
    : { u7, p7, pct: null, tend: "sin datos" };

  // tendencia de cada día frente al día registrado anterior (colores de la gráfica)
  const tendDia = {};
  fechas.forEach((f, i) => {
    tendDia[f] = i === 0 ? "inicio" : cambio(datos[f], datos[fechas[i - 1]]).tend;
  });

  const hoyClave = fmt(hoy);
  return {
    hoy: hoyClave,
    valorHoy: hoyClave in datos ? datos[hoyClave] : null,
    mesHoy: meses.find((m) => m.mes === hoyClave.slice(0, 7)) || null,
    meses, semana, tendDia, total, dias: fechas.length,
  };
}

// ---------- formato ----------

function num(x, dec = 0) {
  const [ent, frac] = Math.abs(x).toFixed(dec).split(".");
  const miles = ent.replace(/\B(?=(\d{3})+(?!\d))/g, ".");
  const signo = x < 0 ? "−" : "";
  return frac && !/^0+$/.test(frac) ? `${signo}${miles},${frac}` : `${signo}${miles}`;
}

function textoCambio(c) {
  switch (c.tend) {
    case "estable": return "estable";
    case "alza": return c.pct === null ? "sube desde 0" : `+${num(c.pct, 1)} %`;
    case "baja": return `${num(c.pct, 1)} %`;
    case "inicio": return "primer mes";
    default: return "sin datos";
  }
}

const FLECHA = { alza: "↗", baja: "↘", estable: "→" };
const SIMBOLO = { alza: "arrow.up.right", baja: "arrow.down.right", estable: "arrow.right" };
const colorTend = (t) => (t === "alza" ? C.verde : t === "baja" ? C.rojo : C.texto2);

// ---------- widget ----------

function crearWidget(datos, familia) {
  const hoy = new Date();
  const r = calcular(datos, hoy);
  const w = new ListWidget();
  w.url = URLScheme.forRunningScript() + "?accion=hoy";
  // refresca cada 30 min y justo después de medianoche, para que "hoy" cambie
  const medianoche = new Date(hoy.getFullYear(), hoy.getMonth(), hoy.getDate() + 1, 0, 1);
  w.refreshAfterDate = new Date(Math.min(hoy.getTime() + 30 * 60 * 1000, medianoche.getTime()));

  if (familia.startsWith("accessory")) {
    accesorio(w, r, familia);
    return w;
  }
  w.backgroundColor = C.fondo;
  w.setPadding(14, 14, 14, 14);
  if (familia === "small") pequeno(w, r);
  else mediano(w, r, datos, hoy, familia === "large" || familia === "extraLarge");
  return w;
}

function bloqueHoy(st, r, tam) {
  const cab = st.addText("LLAMADAS HOY");
  cab.font = Font.semiboldSystemFont(11);
  cab.textColor = C.texto2;
  st.addSpacer(2);
  const v = st.addText(r.valorHoy === null ? "—" : num(r.valorHoy));
  v.font = Font.boldRoundedSystemFont(tam);
  v.textColor = r.valorHoy === null ? C.texto2 : C.texto;
  v.minimumScaleFactor = 0.5;
  v.lineLimit = 1;
  if (r.valorHoy === null) {
    const t = st.addText("Toca para registrar");
    t.font = Font.mediumSystemFont(11);
    t.textColor = C.azul;
  }
}

function lineaTend(st, etiqueta, c) {
  const fila = st.addStack();
  fila.centerAlignContent();
  fila.spacing = 3;
  const color = colorTend(c.tend);
  if (SIMBOLO[c.tend]) {
    const s = SFSymbol.named(SIMBOLO[c.tend]);
    s.applyFont(Font.boldSystemFont(10));
    const img = fila.addImage(s.image);
    img.imageSize = new Size(10, 10);
    img.tintColor = color;
  }
  const e = fila.addText(etiqueta);
  e.font = Font.mediumSystemFont(12);
  e.textColor = C.texto2;
  const t = fila.addText(textoCambio(c));
  t.font = Font.semiboldSystemFont(12);
  t.textColor = color;
  t.lineLimit = 1;
  t.minimumScaleFactor = 0.7;
}

function lineasTendencia(st, r) {
  lineaTend(st, "Semana", r.semana);
  st.addSpacer(3);
  if (r.mesHoy) {
    const nombre = MESES[Number(r.mesHoy.mes.slice(5)) - 1];
    lineaTend(st, nombre[0].toUpperCase() + nombre.slice(1), r.mesHoy);
  } else {
    const t = st.addText("Sin registros este mes");
    t.font = Font.mediumSystemFont(12);
    t.textColor = C.texto2;
  }
}

function pequeno(w, r) {
  bloqueHoy(w, r, 46);
  w.addSpacer();
  lineasTendencia(w, r);
}

function mediano(w, r, datos, hoy, grande) {
  const fila = w.addStack();
  fila.layoutHorizontally();
  fila.topAlignContent();

  const izq = fila.addStack();
  izq.layoutVertically();
  izq.size = new Size(118, grande ? 0 : 127);
  bloqueHoy(izq, r, 40);
  izq.addSpacer();
  lineasTendencia(izq, r);

  fila.addSpacer(12);

  const der = fila.addStack();
  der.layoutVertically();
  const cab = der.addText(`ÚLTIMOS ${DIAS_GRAFICA} DÍAS`);
  cab.font = Font.semiboldSystemFont(11);
  cab.textColor = C.texto2;
  der.addSpacer(8);
  const tam = new Size(165, 82);
  const img = der.addImage(grafica(datos, r.tendDia, hoy, tam));
  img.imageSize = tam;
  der.addSpacer(6);
  const pie = der.addText(r.mesHoy ? `Promedio del mes: ${num(r.mesHoy.promedio, 1)}/día` : " ");
  pie.font = Font.mediumSystemFont(11);
  pie.textColor = C.texto2;
  pie.lineLimit = 1;
  pie.minimumScaleFactor = 0.7;

  if (!grande) return;

  w.addSpacer(18);
  const tit = w.addText("MESES");
  tit.font = Font.semiboldSystemFont(11);
  tit.textColor = C.texto2;
  w.addSpacer(6);
  const ultimos = r.meses.slice(-5).reverse();
  if (!ultimos.length) {
    const t = w.addText("Todavía no hay registros.");
    t.font = Font.systemFont(13);
    t.textColor = C.texto2;
  }
  for (const m of ultimos) {
    const f = w.addStack();
    f.centerAlignContent();
    const n = f.addText(nombreMes(m.mes));
    n.font = Font.mediumSystemFont(14);
    n.textColor = C.texto;
    f.addSpacer();
    const p = f.addText(`${num(m.promedio, 1)}/día`);
    p.font = Font.semiboldRoundedSystemFont(14);
    p.textColor = C.texto;
    f.addSpacer(10);
    const c = f.addText(`${FLECHA[m.tend] || ""} ${textoCambio(m)}`.trim());
    c.font = Font.semiboldSystemFont(13);
    c.textColor = colorTend(m.tend);
    w.addSpacer(5);
  }
  w.addSpacer();
  const tot = w.addText(`${num(r.total)} llamadas en ${num(r.dias)} ${r.dias === 1 ? "día" : "días"} registrados`);
  tot.font = Font.systemFont(11);
  tot.textColor = C.texto2;
}

function grafica(datos, tendDia, hoy, tam) {
  const ctx = new DrawContext();
  ctx.size = tam;
  ctx.opaque = false;
  ctx.respectScreenScale = true;

  const dias = [];
  for (let i = DIAS_GRAFICA - 1; i >= 0; i--) {
    const f = fmt(haceDias(hoy, i));
    dias.push({ f, v: f in datos ? datos[f] : null });
  }
  const max = Math.max(1, ...dias.filter((d) => d.v !== null).map((d) => d.v));
  const hueco = 3;
  const ancho = (tam.width - hueco * (DIAS_GRAFICA - 1)) / DIAS_GRAFICA;
  const alto = tam.height;

  dias.forEach((d, i) => {
    const x = i * (ancho + hueco);
    if (d.v === null) {
      // día sin registro: un punto en la base
      ctx.setFillColor(new Color(BARRA.otro, 0.4));
      ctx.fillEllipse(new Rect(x + ancho / 2 - 1.5, alto - 3, 3, 3));
      return;
    }
    const h = Math.max(3, (d.v / max) * alto);
    const t = tendDia[d.f];
    const color = t === "alza" ? BARRA.alza : t === "baja" ? BARRA.baja : BARRA.otro;
    const p = new Path();
    p.addRoundedRect(new Rect(x, alto - h, ancho, h), 2.5, 2.5);
    ctx.addPath(p);
    ctx.setFillColor(new Color(color, i === DIAS_GRAFICA - 1 ? 1 : 0.8));
    ctx.fillPath();
  });
  return ctx.getImage();
}

// Pantalla de bloqueo: monocromo, el sistema pone los colores.
function accesorio(w, r, familia) {
  const valor = r.valorHoy === null ? "—" : num(r.valorHoy);
  const sem = `${FLECHA[r.semana.tend] || ""} ${textoCambio(r.semana)}`.trim();
  if (familia === "accessoryInline") {
    w.addText(`${valor} llamadas hoy · semana ${sem}`);
    return;
  }
  if (familia === "accessoryCircular") {
    w.addAccessoryWidgetBackground = true;
    w.addSpacer();
    const a = w.addText("hoy");
    a.font = Font.mediumSystemFont(10);
    a.centerAlignText();
    const b = w.addText(valor);
    b.font = Font.boldRoundedSystemFont(18);
    b.minimumScaleFactor = 0.5;
    b.lineLimit = 1;
    b.centerAlignText();
    w.addSpacer();
    return;
  }
  // accessoryRectangular
  const a = w.addText("Llamadas hoy");
  a.font = Font.semiboldSystemFont(12);
  const b = w.addText(valor);
  b.font = Font.boldRoundedSystemFont(22);
  b.minimumScaleFactor = 0.6;
  b.lineLimit = 1;
  const c = w.addText(`Semana ${sem}`);
  c.font = Font.mediumSystemFont(12);
  c.lineLimit = 1;
}

function widgetError(e) {
  const w = new ListWidget();
  w.backgroundColor = C.fondo;
  w.url = URLScheme.forRunningScript();
  const t = w.addText("Llamadas");
  t.font = Font.semiboldSystemFont(13);
  t.textColor = C.texto;
  w.addSpacer(4);
  const m = w.addText(e.message || String(e));
  m.font = Font.systemFont(11);
  m.textColor = C.rojo;
  return w;
}

// ---------- registro desde la app ----------

async function aviso(titulo, mensaje) {
  const a = new Alert();
  a.title = titulo;
  a.message = mensaje;
  a.addAction("OK");
  await a.presentAlert();
}

async function confirmar(titulo, mensaje, accion) {
  const a = new Alert();
  a.title = titulo;
  a.message = mensaje;
  a.addDestructiveAction(accion);
  a.addCancelAction("Cancelar");
  return (await a.presentAlert()) === 0;
}

// Pide el total de un día. Devuelve true si algo cambió.
async function editarDia(datos, f) {
  const existe = f in datos;
  const a = new Alert();
  a.title = f === fmt(new Date()) ? "Llamadas de hoy" : `Llamadas del ${diaMes(f)}`;
  a.message = existe
    ? `Registrado: ${num(datos[f])}. Escribe el total nuevo.`
    : "Escribe el total de llamadas del día.";
  const tf = a.addTextField("Total de llamadas", existe ? String(datos[f]) : "");
  tf.setNumberPadKeyboard();
  a.addAction("Guardar");
  if (existe) a.addDestructiveAction("Borrar este día");
  a.addCancelAction("Cancelar");
  const i = await a.presentAlert();
  if (i === -1) return false;

  if (existe && i === 1) {
    if (!(await confirmar(`¿Borrar el ${diaMes(f)}?`, `Se quitará el registro de ${num(datos[f])} llamadas.`, "Borrar"))) return false;
    delete datos[f];
    guardar(datos);
    return true;
  }

  const txt = a.textFieldValue(0).trim();
  if (!/^\d+$/.test(txt) || Number(txt) > MAX) {
    await aviso("Número inválido", `Escribe un número entero entre 0 y ${num(MAX)}.`);
    return editarDia(datos, f);
  }
  datos[f] = Number(txt);
  guardar(datos);
  return true;
}

async function elegirDia() {
  const dp = new DatePicker();
  dp.initialDate = new Date();
  dp.maximumDate = new Date();
  try {
    return fmt(await dp.pickDate());
  } catch (_) {
    return null; // cancelado
  }
}

async function verWidget(datos) {
  const a = new Alert();
  a.title = "Ver widget";
  ["Pequeño", "Mediano", "Grande"].forEach((o) => a.addAction(o));
  a.addCancelAction("Cancelar");
  const i = await a.presentSheet();
  if (i === -1) return;
  const fam = ["small", "medium", "large"][i];
  const w = crearWidget(datos, fam);
  if (fam === "small") await w.presentSmall();
  else if (fam === "medium") await w.presentMedium();
  else await w.presentLarge();
}

async function exportar(datos) {
  try {
    await DocumentPicker.exportString(aJSON(datos), "llamadas.json");
  } catch (_) { /* cancelado */ }
}

async function importar(datos) {
  let ruta;
  try {
    ruta = await DocumentPicker.openFile();
  } catch (_) {
    return; // cancelado
  }
  let nuevos;
  try {
    nuevos = validar(JSON.parse(fm.readString(ruta)));
  } catch (e) {
    await aviso("No se pudo importar", e.message);
    return;
  }
  const n = Object.keys(nuevos).length;
  const a = new Alert();
  a.title = `Importar ${num(n)} ${n === 1 ? "día" : "días"}`;
  a.message = `Ahora tienes ${num(Object.keys(datos).length)} días registrados.`;
  a.addAction("Combinar (lo importado gana)");
  a.addDestructiveAction("Reemplazar todo");
  a.addCancelAction("Cancelar");
  const i = await a.presentAlert();
  if (i === -1) return;
  guardar(i === 0 ? { ...datos, ...nuevos } : nuevos);
  await aviso("Listo", "Datos importados.");
}

function resumenTexto(r) {
  const partes = [`Hoy: ${r.valorHoy === null ? "sin registrar" : num(r.valorHoy)}`];
  partes.push(`Semana: ${textoCambio(r.semana)}`);
  if (r.mesHoy) partes.push(`${nombreMes(r.mesHoy.mes)}: ${num(r.mesHoy.promedio, 1)}/día (${textoCambio(r.mesHoy)})`);
  partes.push(`${num(r.dias)} días registrados`);
  return partes.join("\n");
}

async function menu() {
  for (;;) {
    let datos;
    try {
      datos = cargar();
    } catch (e) {
      await aviso("No se pudieron leer los datos", e.message);
      return;
    }
    const a = new Alert();
    a.title = "Llamadas";
    a.message = resumenTexto(calcular(datos, new Date()));
    const opciones = ["Registrar hoy", "Corregir otro día", "Ver widget", "Exportar copia (JSON)", "Importar JSON"];
    opciones.forEach((o) => a.addAction(o));
    a.addCancelAction("Cerrar");
    const i = await a.presentSheet();
    if (i === -1) return;
    if (i === 0) await editarDia(datos, fmt(new Date()));
    else if (i === 1) { const f = await elegirDia(); if (f) await editarDia(datos, f); }
    else if (i === 2) await verWidget(datos);
    else if (i === 3) await exportar(datos);
    else if (i === 4) await importar(datos);
  }
}

// ---------- inicio ----------

async function main() {
  if (config.runsInWidget) {
    let w;
    try {
      w = crearWidget(cargar(), config.widgetFamily || "small");
    } catch (e) {
      w = widgetError(e);
    }
    Script.setWidget(w);
    return;
  }

  // Desde Atajos (Botón de Acción, toque trasero): un número como parámetro lo
  // guarda directo como el total de hoy, sin preguntar.
  const param = args.shortcutParameter;
  if (param !== null && param !== undefined && /^\d+$/.test(String(param).trim())) {
    const n = Number(String(param).trim());
    if (n <= MAX) {
      const datos = cargar();
      datos[fmt(new Date())] = n;
      guardar(datos);
      Script.setShortcutOutput(`Guardado: ${num(n)} llamadas hoy`);
      return;
    }
  }

  // Al tocar el widget (o desde Atajos sin número): pedir el total de hoy.
  const accion = args.queryParameters && args.queryParameters.accion;
  if (accion === "hoy" || config.runsWithSiri) {
    try {
      await editarDia(cargar(), fmt(new Date()));
    } catch (e) {
      await aviso("No se pudieron leer los datos", e.message);
    }
    return;
  }

  await menu();
}

await main();
Script.complete();
