// Exportar a Excel (.xlsx) y reporte en PDF, por rango de fechas o comparando dos meses.
// Todo con la biblioteca estándar: el .xlsx es un zip de XML y el PDF se escribe a mano.
package main

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"
)

// ---------- datos del periodo ----------

type diaReporte struct {
	Fecha    string
	Llamadas int
	Pct      *float64 // frente al día registrado anterior
	Tend     string   // alza | baja | estable | inicio
	Futuro   bool
}

type bloque struct {
	Titulo     string
	Desde      string
	Hasta      string
	Dias       []diaReporte
	Total      int
	Registros  int
	Promedio   float64
	MejorDia   string
	MejorValor int
}

var (
	nombresMes = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
	nombresDia = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
)

func fechaLarga(f string) string {
	t, _ := time.Parse(formatoFecha, f)
	return fmt.Sprintf("%s %d de %s de %d", nombresDia[t.Weekday()], t.Day(), nombresMes[t.Month()-1], t.Year())
}

func fechaCorta(f string) string {
	t, _ := time.Parse(formatoFecha, f)
	return fmt.Sprintf("%d %s", t.Day(), nombresMes[t.Month()-1][:3])
}

func nombreDeMes(m string) string { // "2026-12" -> "Diciembre de 2026"
	t, _ := time.Parse("2006-01", m)
	n := nombresMes[t.Month()-1]
	return strings.ToUpper(n[:1]) + n[1:] + fmt.Sprintf(" de %d", t.Year())
}

// armarBloque junta los días registrados del rango; cada día se compara con el registrado anterior
// (aunque ese anterior quede fuera del rango). Los días futuros se listan pero no suman.
func armarBloque(datos map[string]int, desde, hasta, titulo, hoy string) bloque {
	todas := make([]string, 0, len(datos))
	for f := range datos {
		todas = append(todas, f)
	}
	sort.Strings(todas)
	b := bloque{Titulo: titulo, Desde: desde, Hasta: hasta}
	for i, f := range todas {
		if f < desde || f > hasta {
			continue
		}
		d := diaReporte{Fecha: f, Llamadas: datos[f], Tend: "inicio", Futuro: f > hoy}
		if i > 0 {
			d.Pct, d.Tend = cambio(float64(d.Llamadas), float64(datos[todas[i-1]]))
		}
		b.Dias = append(b.Dias, d)
		if d.Futuro {
			continue
		}
		b.Total += d.Llamadas
		b.Registros++
		if b.MejorDia == "" || d.Llamadas > b.MejorValor {
			b.MejorDia, b.MejorValor = f, d.Llamadas
		}
	}
	if b.Registros > 0 {
		b.Promedio = redondear(float64(b.Total) / float64(b.Registros))
	}
	return b
}

func finDeMes(m string) string {
	t, _ := time.Parse("2006-01", m)
	return t.AddDate(0, 1, -1).Format(formatoFecha)
}

// ---------- petición ----------

type pedidoReporte struct {
	A, B      bloque // B solo en comparación
	Comparar  bool
	Periodo   string // texto del periodo
	Cambio    *float64
	Tendencia string
	Contra    string // con qué se compara la tendencia
}

func leerPedido(r *http.Request, datos map[string]int) (pedidoReporte, string) {
	hoy := time.Now().Format(formatoFecha)
	q := r.URL.Query()
	var p pedidoReporte
	if mes, otro := q.Get("mes"), q.Get("comparar"); mes != "" || otro != "" {
		if _, err := time.Parse("2006-01", mes); err != nil {
			return p, "mes inválido, use AAAA-MM"
		}
		if _, err := time.Parse("2006-01", otro); err != nil {
			return p, "mes a comparar inválido, use AAAA-MM"
		}
		p.Comparar = true
		p.A = armarBloque(datos, mes+"-01", finDeMes(mes), nombreDeMes(mes), hoy)
		p.B = armarBloque(datos, otro+"-01", finDeMes(otro), nombreDeMes(otro), hoy)
		p.Periodo = p.A.Titulo + " frente a " + strings.ToLower(p.B.Titulo[:1]) + p.B.Titulo[1:]
		p.Contra = "que en " + strings.ToLower(p.B.Titulo)
		if p.A.Registros > 0 && p.B.Registros > 0 {
			p.Cambio, p.Tendencia = cambio(p.A.Promedio, p.B.Promedio)
		}
		return p, ""
	}
	desde, hasta := q.Get("desde"), q.Get("hasta")
	td, e1 := time.Parse(formatoFecha, desde)
	th, e2 := time.Parse(formatoFecha, hasta)
	if e1 != nil || e2 != nil {
		return p, "rango inválido, use desde y hasta con AAAA-MM-DD"
	}
	if th.Before(td) {
		td, th = th, td
		desde, hasta = hasta, desde
	}
	if th.Sub(td) > 3*366*24*time.Hour {
		return p, "el rango puede ser de hasta 3 años"
	}
	p.A = armarBloque(datos, desde, hasta, "Periodo", hoy)
	if desde == hasta {
		p.Periodo = strings.ToUpper(fechaLarga(desde)[:1]) + fechaLarga(desde)[1:]
	} else {
		p.Periodo = "Del " + fechaLarga(desde) + " al " + fechaLarga(hasta)
	}
	// tendencia: contra el periodo anterior del mismo largo
	largo := int(th.Sub(td).Hours()/24) + 1
	antDesde := td.AddDate(0, 0, -largo).Format(formatoFecha)
	antHasta := td.AddDate(0, 0, -1).Format(formatoFecha)
	ant := armarBloque(datos, antDesde, antHasta, "Anterior", hoy)
	if p.A.Registros > 0 && ant.Registros > 0 {
		p.Cambio, p.Tendencia = cambio(p.A.Promedio, ant.Promedio)
		if largo == 1 {
			p.Contra = "que el día anterior"
		} else {
			p.Contra = fmt.Sprintf("que los %d días anteriores", largo)
		}
	}
	return p, ""
}

func nombreArchivo(p pedidoReporte, ext string) string {
	if p.Comparar {
		return fmt.Sprintf("llamadas_%s_vs_%s.%s", p.A.Desde[:7], p.B.Desde[:7], ext)
	}
	if p.A.Desde == p.A.Hasta {
		return fmt.Sprintf("llamadas_%s.%s", p.A.Desde, ext)
	}
	return fmt.Sprintf("llamadas_%s_a_%s.%s", p.A.Desde, p.A.Hasta, ext)
}

func manejarExportar(almacen *Almacen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, msg := leerPedido(r, almacen.copia())
		if msg != "" {
			errorJSON(w, http.StatusBadRequest, msg)
			return
		}
		var cuerpo []byte
		var err error
		var tipo, ext string
		switch r.URL.Query().Get("formato") {
		case "xlsx":
			cuerpo, err = generarXLSX(p)
			tipo, ext = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "xlsx"
		case "pdf":
			cuerpo, err = generarPDF(p)
			tipo, ext = "application/pdf", "pdf"
		default:
			errorJSON(w, http.StatusBadRequest, "formato debe ser xlsx o pdf")
			return
		}
		if err != nil {
			errorJSON(w, http.StatusInternalServerError, "no se pudo generar el archivo: "+err.Error())
			return
		}
		w.Header().Set("Content-Type", tipo)
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nombreArchivo(p, ext)))
		w.Header().Set("Cache-Control", "no-store")
		w.Write(cuerpo)
		log.Printf("exportó %s: %s", ext, p.Periodo) // la descarga es un enlace normal: no lleva la marca de pestaña
	}
}

// ---------- Excel (.xlsx) ----------

func xmlEsc(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// hoja arma una hoja de cálculo celda por celda.
type hoja struct {
	nombre string
	filas  []string
	anchos []float64
}

func colLetra(i int) string { return string(rune('A' + i)) }

type celda struct {
	texto  string
	num    *float64
	estilo int // 0 normal, 1 encabezado, 2 fecha, 3 porcentaje, 4 decimal, 5 título
}

func ct(s string) celda              { return celda{texto: s} }
func ctEst(s string, e int) celda    { return celda{texto: s, estilo: e} }
func cn(v float64) celda             { return celda{num: &v} }
func cnEst(v float64, e int) celda   { return celda{num: &v, estilo: e} }
func cnPtr(v *float64, e int) celda  { return celda{num: v, estilo: e} }
func (h *hoja) fila(celdas ...celda) { h.filas = append(h.filas, filaXML(len(h.filas)+1, celdas)) }
func (h *hoja) vacia()               { h.filas = append(h.filas, fmt.Sprintf(`<row r="%d"/>`, len(h.filas)+1)) }
func serialExcel(f string) float64 {
	t, _ := time.Parse(formatoFecha, f)
	return t.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)).Hours() / 24
}

func filaXML(n int, celdas []celda) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<row r="%d">`, n)
	for i, c := range celdas {
		ref := fmt.Sprintf("%s%d", colLetra(i), n)
		switch {
		case c.num != nil:
			fmt.Fprintf(&b, `<c r="%s" s="%d"><v>%s</v></c>`, ref, c.estilo, strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.6f", *c.num), "0"), "."))
		case c.texto != "":
			fmt.Fprintf(&b, `<c r="%s" s="%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, c.estilo, xmlEsc(c.texto))
		}
	}
	b.WriteString("</row>")
	return b.String()
}

func (h hoja) xml() string {
	var cols strings.Builder
	if len(h.anchos) > 0 {
		cols.WriteString("<cols>")
		for i, a := range h.anchos {
			fmt.Fprintf(&cols, `<col min="%d" max="%d" width="%.1f" customWidth="1"/>`, i+1, i+1, a)
		}
		cols.WriteString("</cols>")
	}
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		cols.String() + `<sheetData>` + strings.Join(h.filas, "") + `</sheetData></worksheet>`
}

func tendTexto(t string) string {
	return map[string]string{"alza": "Sube", "baja": "Baja", "estable": "Estable", "inicio": "Primer día"}[t]
}

func hojaResumen(p pedidoReporte) hoja {
	h := hoja{nombre: "Resumen", anchos: []float64{26, 20, 20, 16}}
	h.fila(ctEst("Contador de llamadas", 5))
	h.fila(ct(p.Periodo))
	h.fila(ct("Generado el " + fechaLarga(time.Now().Format(formatoFecha))))
	h.vacia()
	mejor := func(b bloque) celda {
		if b.MejorDia == "" {
			return ct("—")
		}
		return ct(fmt.Sprintf("%s (%d)", fechaCorta(b.MejorDia), b.MejorValor))
	}
	if p.Comparar {
		h.fila(ctEst("Indicador", 1), ctEst(p.A.Titulo, 1), ctEst(p.B.Titulo, 1))
		h.fila(ct("Total de llamadas"), cn(float64(p.A.Total)), cn(float64(p.B.Total)))
		h.fila(ct("Días registrados"), cn(float64(p.A.Registros)), cn(float64(p.B.Registros)))
		h.fila(ct("Promedio al día"), cnEst(p.A.Promedio, 4), cnEst(p.B.Promedio, 4))
		h.fila(ct("Mejor día"), mejor(p.A), mejor(p.B))
	} else {
		h.fila(ctEst("Indicador", 1), ctEst("Valor", 1))
		h.fila(ct("Total de llamadas"), cn(float64(p.A.Total)))
		h.fila(ct("Días registrados"), cn(float64(p.A.Registros)))
		h.fila(ct("Promedio al día"), cnEst(p.A.Promedio, 4))
		h.fila(ct("Mejor día"), mejor(p.A))
	}
	if p.Tendencia != "" {
		h.vacia()
		cambioTxt := "Estable"
		if p.Tendencia == "alza" {
			cambioTxt = "En alza"
		} else if p.Tendencia == "baja" {
			cambioTxt = "A la baja"
		}
		if p.Cambio != nil {
			h.fila(ct("Tendencia"), ct(cambioTxt), cnEst(*p.Cambio/100, 3), ct(p.Contra))
		} else {
			h.fila(ct("Tendencia"), ct(cambioTxt), ct(""), ct(p.Contra))
		}
	}
	return h
}

func hojaDias(nombre string, b bloque) hoja {
	h := hoja{nombre: nombre, anchos: []float64{14, 12, 12, 20, 14}}
	h.fila(ctEst("Fecha", 1), ctEst("Día", 1), ctEst("Llamadas", 1), ctEst("Frente al anterior", 1), ctEst("Tendencia", 1))
	for _, d := range b.Dias {
		t, _ := time.Parse(formatoFecha, d.Fecha)
		dia := nombresDia[t.Weekday()]
		if d.Futuro {
			dia += " (futuro)"
		}
		var pct celda
		if d.Pct != nil {
			v := *d.Pct / 100
			pct = cnPtr(&v, 3)
		}
		h.fila(cnEst(serialExcel(d.Fecha), 2), ct(dia), cn(float64(d.Llamadas)), pct, ct(tendTexto(d.Tend)))
	}
	if len(b.Dias) == 0 {
		h.fila(ct("Sin registros en este periodo"))
	}
	return h
}

func nombreHoja(s string) string { // Excel: máximo 31 caracteres, sin : \ / ? * [ ]
	s = strings.NewReplacer(":", "", "\\", "", "/", "", "?", "", "*", "", "[", "", "]", "").Replace(s)
	if r := []rune(s); len(r) > 31 {
		s = string(r[:31])
	}
	return s
}

func generarXLSX(p pedidoReporte) ([]byte, error) {
	hojas := []hoja{hojaResumen(p)}
	if p.Comparar {
		hojas = append(hojas, hojaDias(nombreHoja(p.A.Titulo), p.A), hojaDias(nombreHoja(p.B.Titulo), p.B))
	} else {
		hojas = append(hojas, hojaDias("Días", p.A))
	}

	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	escribir := func(nombre, contenido string) error {
		w, err := z.Create(nombre)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(contenido))
		return err
	}
	var tipos, rels, lista strings.Builder
	for i, h := range hojas {
		fmt.Fprintf(&tipos, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
		fmt.Fprintf(&lista, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlEsc(h.nombre), i+1, i+1)
	}
	partes := []struct{ nombre, contenido string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` + tipos.String() + `</Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` + lista.String() + `</sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels.String() + fmt.Sprintf(`<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, len(hojas)+1) + `</Relationships>`},
		// estilos: 0 normal, 1 encabezado en negrita con fondo gris, 2 fecha, 3 porcentaje, 4 decimal, 5 título
		{"xl/styles.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
			`<numFmts count="2"><numFmt numFmtId="164" formatCode="dd/mm/yyyy"/><numFmt numFmtId="165" formatCode="0.0"/></numFmts>` +
			`<fonts count="3"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="16"/><name val="Calibri"/></font></fonts>` +
			`<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FFF5F5F7"/></patternFill></fill></fills>` +
			`<borders count="1"><border/></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
			`<cellXfs count="6"><xf xfId="0"/><xf xfId="0" fontId="1" fillId="2" applyFont="1" applyFill="1"/><xf xfId="0" numFmtId="164" applyNumberFormat="1"/><xf xfId="0" numFmtId="9" applyNumberFormat="1"/><xf xfId="0" numFmtId="165" applyNumberFormat="1"/><xf xfId="0" fontId="2" applyFont="1"/></cellXfs>` +
			`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>` +
			`</styleSheet>`},
	}
	for _, pt := range partes {
		if err := escribir(pt.nombre, pt.contenido); err != nil {
			return nil, err
		}
	}
	for i, h := range hojas {
		if err := escribir(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), h.xml()); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ---------- PDF ----------

// colores (RGB 0–1) con la paleta de la página
type rgb struct{ r, g, b float64 }

var (
	cTexto   = rgb{.114, .114, .122}
	cTexto2  = rgb{.431, .431, .451}
	cLosa    = rgb{.961, .961, .969}
	cLinea   = rgb{.898, .898, .918}
	cBarra   = rgb{.820, .820, .839}
	cAzul    = rgb{0, .443, .890}
	cVerde   = rgb{.141, .541, .239}
	cRojo    = rgb{.843, 0, .082}
	cBlanco  = rgb{1, 1, 1}
	anchoPag = 595.28
	altoPag  = 841.89
)

func colorTend(t string) rgb {
	switch t {
	case "alza":
		return cVerde
	case "baja":
		return cRojo
	}
	return cBarra
}

// anchos de Helvetica (por 1000 unidades) para alinear y centrar texto
var anchoHelv = func() map[rune]float64 {
	m := map[rune]float64{
		' ': 278, '!': 278, '"': 355, '#': 556, '$': 556, '%': 889, '&': 667, '\'': 191, '(': 333, ')': 333,
		'*': 389, '+': 584, ',': 278, '-': 333, '.': 278, '/': 278, ':': 278, ';': 278, '<': 584, '=': 584,
		'>': 584, '?': 556, '@': 1015, '[': 278, '\\': 278, ']': 278, '^': 469, '_': 556, '`': 333,
		'{': 334, '|': 260, '}': 334, '~': 584, '—': 1000,
	}
	for c := '0'; c <= '9'; c++ {
		m[c] = 556
	}
	may := map[rune]float64{'A': 667, 'B': 667, 'C': 722, 'D': 722, 'E': 667, 'F': 611, 'G': 778, 'H': 722, 'I': 278, 'J': 500, 'K': 667, 'L': 556, 'M': 833, 'N': 722, 'O': 778, 'P': 667, 'Q': 778, 'R': 722, 'S': 667, 'T': 611, 'U': 722, 'V': 667, 'W': 944, 'X': 667, 'Y': 667, 'Z': 611}
	min := map[rune]float64{'a': 556, 'b': 556, 'c': 500, 'd': 556, 'e': 556, 'f': 278, 'g': 556, 'h': 556, 'i': 222, 'j': 222, 'k': 500, 'l': 222, 'm': 833, 'n': 556, 'o': 556, 'p': 556, 'q': 556, 'r': 333, 's': 500, 't': 278, 'u': 556, 'v': 500, 'w': 722, 'x': 500, 'y': 500, 'z': 500}
	for k, v := range may {
		m[k] = v
	}
	for k, v := range min {
		m[k] = v
	}
	return m
}()

var baseLetra = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n", "ü", "u", "Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "Ñ", "N")

func anchoTexto(s string, tam float64, negrita bool) float64 {
	total := 0.0
	for _, r := range baseLetra.Replace(s) {
		w, ok := anchoHelv[r]
		if !ok {
			w = 556
		}
		total += w
	}
	if negrita {
		total *= 1.06
	}
	return total * tam / 1000
}

// a WinAnsi (Latin-1 para los acentos del español) y con ( ) \ escapados
func textoPDF(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '—' || r == '–':
			b.WriteByte(0x96)
		case r < 256:
			b.WriteByte(byte(r))
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}

type pdfDoc struct {
	paginas []*bytes.Buffer
	cur     *bytes.Buffer
}

func (d *pdfDoc) nuevaPagina() {
	d.cur = &bytes.Buffer{}
	d.paginas = append(d.paginas, d.cur)
}

// y se mide desde arriba de la página, como en la pantalla
func (d *pdfDoc) texto(x, y, tam float64, negrita bool, c rgb, s string) {
	f := "F1"
	if negrita {
		f = "F2"
	}
	fmt.Fprintf(d.cur, "BT /%s %.1f Tf %.3f %.3f %.3f rg %.2f %.2f Td (%s) Tj ET\n", f, tam, c.r, c.g, c.b, x, altoPag-y, textoPDF(s))
}

func (d *pdfDoc) textoDer(xDer, y, tam float64, negrita bool, c rgb, s string) {
	d.texto(xDer-anchoTexto(s, tam, negrita), y, tam, negrita, c, s)
}

func (d *pdfDoc) textoCentro(xc, y, tam float64, negrita bool, c rgb, s string) {
	d.texto(xc-anchoTexto(s, tam, negrita)/2, y, tam, negrita, c, s)
}

func (d *pdfDoc) rect(x, y, w, h float64, c rgb) {
	fmt.Fprintf(d.cur, "%.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f\n", c.r, c.g, c.b, x, altoPag-y-h, w, h)
}

// rectángulo con esquinas redondeadas (curvas de Bézier)
func (d *pdfDoc) rectRed(x, y, w, h, r float64, c rgb) {
	if r*2 > h {
		r = h / 2
	}
	if r*2 > w {
		r = w / 2
	}
	k := 0.5523 * r
	y0 := altoPag - y - h
	fmt.Fprintf(d.cur, "%.3f %.3f %.3f rg %.2f %.2f m %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c f\n",
		c.r, c.g, c.b,
		x+r, y0, x+w-r, y0, x+w-r+k, y0, x+w, y0+r-k, x+w, y0+r,
		x+w, y0+h-r, x+w, y0+h-r+k, x+w-r+k, y0+h, x+w-r, y0+h,
		x+r, y0+h, x+r-k, y0+h, x, y0+h-r+k, x, y0+h-r,
		x, y0+r, x, y0+r-k, x+r-k, y0, x+r, y0)
}

func (d *pdfDoc) linea(x1, y1, x2, y2, grosor float64, c rgb) {
	fmt.Fprintf(d.cur, "%.3f %.3f %.3f RG %.2f w %.2f %.2f m %.2f %.2f l S\n", c.r, c.g, c.b, grosor, x1, altoPag-y1, x2, altoPag-y2)
}

// flecha de tendencia: triángulo hacia arriba (alza) o hacia abajo (baja), centrado en (x, y)
func (d *pdfDoc) flecha(x, y, tam float64, tend string) {
	c := colorTend(tend)
	yy := altoPag - y
	h := tam * 0.5
	if tend == "alza" {
		fmt.Fprintf(d.cur, "%.3f %.3f %.3f rg %.2f %.2f m %.2f %.2f l %.2f %.2f l f\n", c.r, c.g, c.b, x-h, yy-h*0.8, x+h, yy-h*0.8, x, yy+h*0.8)
	} else if tend == "baja" {
		fmt.Fprintf(d.cur, "%.3f %.3f %.3f rg %.2f %.2f m %.2f %.2f l %.2f %.2f l f\n", c.r, c.g, c.b, x-h, yy+h*0.8, x+h, yy+h*0.8, x, yy-h*0.8)
	}
}

func (d *pdfDoc) bytes() ([]byte, error) {
	var out bytes.Buffer
	offsets := []int{}
	obj := func(cuerpo string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), cuerpo)
	}
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	n := len(d.paginas)
	// 1 catálogo, 2 páginas, 3 y 4 fuentes, luego por página: página + contenido
	kids := make([]string, n)
	for i := range d.paginas {
		kids[i] = fmt.Sprintf("%d 0 R", 5+i*2)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	for i, p := range d.paginas {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", anchoPag, altoPag, 6+i*2))
		var z bytes.Buffer
		zw := zlib.NewWriter(&z)
		if _, err := zw.Write(p.Bytes()); err != nil {
			return nil, err
		}
		zw.Close()
		obj(fmt.Sprintf("<< /Length %d /Filter /FlateDecode >>\nstream\n%s\nendstream", z.Len(), z.String()))
	}
	inicioXref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, inicioXref)
	return out.Bytes(), nil
}

func numES(v float64) string { // 1234.5 -> "1.234,5"
	neg := v < 0
	v = math.Abs(v)
	entero := int64(v)
	dec := int(math.Round((v - float64(entero)) * 10))
	if dec == 10 {
		entero++
		dec = 0
	}
	s := fmt.Sprintf("%d", entero)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	if dec > 0 {
		s += fmt.Sprintf(",%d", dec)
	}
	if neg {
		s = "-" + s
	}
	return s
}

func pctES(p *float64) string {
	if p == nil {
		return "desde 0"
	}
	return fmt.Sprintf("%s %%", numES(math.Round(math.Abs(*p))))
}

const margen = 48.0

func generarPDF(p pedidoReporte) ([]byte, error) {
	d := &pdfDoc{}
	d.nuevaPagina()
	ancho := anchoPag - margen*2

	// encabezado
	d.texto(margen, 64, 24, true, cTexto, "Contador de llamadas")
	d.texto(margen, 86, 11, false, cTexto2, p.Periodo)
	d.textoDer(anchoPag-margen, 64, 9, false, cTexto2, "Generado el "+fechaLarga(time.Now().Format(formatoFecha)))
	y := 112.0

	// tendencia
	if p.Tendencia != "" {
		frase := map[string]string{"alza": "En alza.", "baja": "A la baja.", "estable": "Estable."}[p.Tendencia]
		detalle := p.Contra
		if p.Tendencia != "estable" {
			mm := "más"
			if p.Tendencia == "baja" {
				mm = "menos"
			}
			detalle = fmt.Sprintf("%s %s %s", pctES(p.Cambio), mm, p.Contra)
		} else {
			detalle = "casi igual " + p.Contra
		}
		d.rectRed(margen, y, ancho, 36, 10, cLosa)
		if p.Tendencia == "estable" {
			d.rect(margen+16, y+17, 12, 2.5, cTexto2)
		} else {
			d.flecha(margen+22, y+18, 13, p.Tendencia)
		}
		d.texto(margen+38, y+23, 14, true, cTexto, frase)
		c := colorTend(p.Tendencia)
		if p.Tendencia == "estable" {
			c = cTexto2
		}
		d.texto(margen+38+anchoTexto(frase, 14, true)+8, y+23, 11, false, c, detalle)
		y += 50
	}

	// resumen
	tarjetas := func(b bloque, yy float64, titulo string) float64 {
		if titulo != "" {
			d.texto(margen, yy+10, 12, true, cTexto, titulo)
			yy += 20
		}
		mejor := "—"
		if b.MejorDia != "" {
			mejor = fmt.Sprintf("%s (%d)", fechaCorta(b.MejorDia), b.MejorValor)
		}
		datos := [][2]string{
			{"Total de llamadas", numES(float64(b.Total))},
			{"Días registrados", numES(float64(b.Registros))},
			{"Promedio al día", numES(b.Promedio)},
			{"Mejor día", mejor},
		}
		gap := 10.0
		w := (ancho - gap*3) / 4
		for i, kv := range datos {
			x := margen + float64(i)*(w+gap)
			d.rectRed(x, yy, w, 58, 10, cLosa)
			d.texto(x+12, yy+18, 8.5, false, cTexto2, kv[0])
			tam := 20.0
			if anchoTexto(kv[1], tam, true) > w-24 {
				tam = 13
			}
			d.texto(x+12, yy+44, tam, true, cTexto, kv[1])
		}
		return yy + 72
	}

	if p.Comparar {
		y = tarjetas(p.A, y, p.A.Titulo)
		y = tarjetas(p.B, y, p.B.Titulo)
	} else {
		y = tarjetas(p.A, y, "")
	}

	// gráfico de barras por día
	grafico := func(b bloque, yy float64, titulo string) float64 {
		dias := b.Dias
		if len(dias) == 0 {
			return yy
		}
		if len(dias) > 31 {
			dias = dias[len(dias)-31:]
			titulo += " (últimos 31 días registrados)"
		}
		alto := 150.0
		d.rectRed(margen, yy, ancho, alto+80, 12, cLosa)
		d.texto(margen+16, yy+22, 11, true, cTexto, titulo)
		maxV := 1
		for _, x := range dias {
			if x.Llamadas > maxV {
				maxV = x.Llamadas
			}
		}
		slot := math.Min(36, (ancho-32)/float64(len(dias)))
		bw := slot * 0.7
		total := slot * float64(len(dias))
		x0 := margen + (ancho-total)/2
		base := yy + 34 + alto
		for i, x := range dias {
			h := math.Max(2, float64(x.Llamadas)/float64(maxV)*(alto-20))
			cx := x0 + slot*float64(i) + slot/2
			c := colorTend(x.Tend)
			if x.Futuro { // más claro
				c = rgb{c.r + (1-c.r)*.55, c.g + (1-c.g)*.55, c.b + (1-c.b)*.55}
			}
			d.rectRed(cx-bw/2, base-h, bw, h, math.Min(4, bw/3), c)
			etiqueta := numES(float64(x.Llamadas))
			tam := math.Min(8, slot*0.32)
			d.textoCentro(cx, base-h-4, tam, true, cTexto2, etiqueta)
			t, _ := time.Parse(formatoFecha, x.Fecha)
			d.textoCentro(cx, base+12, math.Min(7.5, slot*0.3), false, cTexto2, fmt.Sprintf("%d/%d", t.Day(), int(t.Month())))
		}
		// leyenda
		ly := yy + alto + 68
		lx := margen + 16
		for _, l := range []struct {
			c rgb
			t string
		}{{cVerde, "Subió frente al día anterior"}, {cRojo, "Bajó"}, {cBarra, "Casi igual o primer día"}} {
			d.rectRed(lx, ly-7, 8, 8, 2, l.c)
			d.texto(lx+12, ly, 8, false, cTexto2, l.t)
			lx += 22 + anchoTexto(l.t, 8, false)
		}
		return yy + alto + 94
	}

	if p.Comparar {
		y = grafico(p.A, y, "Llamadas por día: "+p.A.Titulo)
	} else {
		y = grafico(p.A, y, "Llamadas por día")
	}

	// tabla de días (con páginas nuevas si hace falta)
	tabla := func(b bloque, yy float64, titulo string) float64 {
		cols := []float64{margen + 8, margen + 260, anchoPag - margen - 8}
		encabezado := func(yy float64) float64 {
			d.texto(margen, yy+12, 12, true, cTexto, titulo)
			yy += 26
			d.texto(cols[0], yy, 8.5, true, cTexto2, "Fecha")
			d.textoDer(cols[1], yy, 8.5, true, cTexto2, "Llamadas")
			d.textoDer(cols[2], yy, 8.5, true, cTexto2, "Frente al anterior")
			d.linea(margen, yy+6, anchoPag-margen, yy+6, 0.8, cBarra)
			return yy + 22
		}
		if yy > altoPag-120 {
			d.nuevaPagina()
			yy = 56
		}
		yy = encabezado(yy)
		if len(b.Dias) == 0 {
			d.texto(cols[0], yy, 10, false, cTexto2, "Sin registros en este periodo.")
			return yy + 24
		}
		for i := len(b.Dias) - 1; i >= 0; i-- { // del más reciente al más antiguo
			x := b.Dias[i]
			if yy > altoPag-56 {
				d.nuevaPagina()
				yy = encabezado(56)
			}
			nombre := fechaLarga(x.Fecha)
			nombre = strings.ToUpper(nombre[:1]) + nombre[1:]
			d.texto(cols[0], yy, 10, false, cTexto, nombre)
			if x.Futuro {
				d.texto(cols[0]+anchoTexto(nombre, 10, false)+6, yy, 8, false, cTexto2, "(futuro)")
			}
			d.textoDer(cols[1], yy, 10, true, cTexto, numES(float64(x.Llamadas)))
			switch x.Tend {
			case "alza", "baja":
				txt := pctES(x.Pct)
				d.textoDer(cols[2], yy, 10, true, colorTend(x.Tend), txt)
				d.flecha(cols[2]-anchoTexto(txt, 10, true)-8, yy-3.5, 7, x.Tend)
			case "estable":
				d.textoDer(cols[2], yy, 10, false, cTexto2, "Estable")
			default:
				d.textoDer(cols[2], yy, 10, false, cTexto2, "Primer día")
			}
			d.linea(margen, yy+7, anchoPag-margen, yy+7, 0.5, cLinea)
			yy += 21
		}
		return yy + 14
	}

	if p.Comparar {
		y = tabla(p.A, y, p.A.Titulo)
		y = tabla(p.B, y, p.B.Titulo)
	} else {
		tabla(p.A, y, "Días registrados")
	}

	// pie con número de página
	for i, pg := range d.paginas {
		d.cur = pg
		d.textoCentro(anchoPag/2, altoPag-24, 8, false, cTexto2, fmt.Sprintf("Página %d de %d", i+1, len(d.paginas)))
	}
	return d.bytes()
}
