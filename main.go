// Contador de "mis llamadas": registro diario con memoria en disco
// y estadísticas por mes (alza / baja / estable).
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

//go:embed index.html logo-contador.png favicon.ico
var static embed.FS

const formatoFecha = "2006-01-02"
const direccionLocal = "127.0.0.1:8080"

// El instalador compila CallCounter.exe con este modo habilitado.
var modoEscritorio = "no"

// umbral (en %) para considerar que hay cambio real entre periodos
const umbralTendencia = 5.0

// ---------- almacenamiento ----------

type Almacen struct {
	mu      sync.Mutex
	ruta    string
	Llamada map[string]int // "YYYY-MM-DD" -> cantidad
}

func abrirAlmacen(ruta string) (*Almacen, error) {
	a := &Almacen{ruta: ruta, Llamada: map[string]int{}}
	b, err := os.ReadFile(ruta)
	if os.IsNotExist(err) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &a.Llamada); err != nil {
			return nil, fmt.Errorf("archivo de datos dañado (%s): %w", ruta, err)
		}
	}
	return a, nil
}

func (a *Almacen) guardar() error {
	b, err := json.MarshalIndent(a.Llamada, "", "  ")
	if err != nil {
		return err
	}
	return guardarEnDisco(a.ruta, b)
}

// guardarEnDisco reemplaza el archivo solo después de escribir la copia completa.
func guardarEnDisco(ruta string, b []byte) error {
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

func (a *Almacen) fijar(fecha string, n int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Llamada[fecha] = n
	return a.guardar()
}

// sumar aplica +1 / −1 sobre el valor guardado (no sobre lo que muestra una pestaña),
// así dos ventanas abiertas no se pisan. Nunca baja de 0.
func (a *Almacen) sumar(fecha string, delta int) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := a.Llamada[fecha] + delta
	if n < 0 {
		n = 0
	}
	if n > 100000 {
		n = 100000
	}
	a.Llamada[fecha] = n
	return n, a.guardar()
}

func (a *Almacen) borrar(fecha string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.Llamada, fecha)
	return a.guardar()
}

func (a *Almacen) copia() map[string]int {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := make(map[string]int, len(a.Llamada))
	for k, v := range a.Llamada {
		c[k] = v
	}
	return c
}

// ---------- estadísticas ----------

type Registro struct {
	Fecha    string `json:"fecha"`
	Llamadas int    `json:"llamadas"`
}

type Mes struct {
	Mes        string   `json:"mes"` // "YYYY-MM"
	Total      int      `json:"total"`
	Dias       int      `json:"dias"`
	Promedio   float64  `json:"promedio"` // llamadas por día registrado
	MejorDia   string   `json:"mejorDia"`
	MejorValor int      `json:"mejorValor"`
	CambioPct  *float64 `json:"cambioPct"` // vs. promedio del mes anterior registrado
	Tendencia  string   `json:"tendencia"` // alza | baja | estable | inicio
}

type Semana struct {
	Ultimos7  *float64 `json:"ultimos7"`
	Previos7  *float64 `json:"previos7"`
	CambioPct *float64 `json:"cambioPct"`
	Tendencia string   `json:"tendencia"`
}

type Resumen struct {
	Hoy       string     `json:"hoy"`
	Registros []Registro `json:"registros"` // más reciente primero
	Meses     []Mes      `json:"meses"`     // más antiguo primero
	Semana    Semana     `json:"semana"`
	Total     int        `json:"total"`
	Dias      int        `json:"dias"`
	Promedio  float64    `json:"promedio"`
}

func redondear(x float64) float64 { return math.Round(x*100) / 100 }

func tendencia(pct float64) string {
	switch {
	case pct > umbralTendencia:
		return "alza"
	case pct < -umbralTendencia:
		return "baja"
	default:
		return "estable"
	}
}

func cambio(actual, anterior float64) (*float64, string) {
	if anterior == 0 {
		if actual == 0 {
			v := 0.0
			return &v, "estable"
		}
		return nil, "alza" // de 0 a algo: subida sin % calculable
	}
	v := redondear((actual - anterior) / anterior * 100)
	return &v, tendencia(v)
}

func calcular(datos map[string]int, hoy time.Time) Resumen {
	r := Resumen{Hoy: hoy.Format(formatoFecha), Registros: []Registro{}, Meses: []Mes{}}

	fechas := make([]string, 0, len(datos))
	for f := range datos {
		fechas = append(fechas, f)
	}
	sort.Strings(fechas)

	porMes := map[string]*Mes{}
	orden := []string{}
	hoyTxt := hoy.Format(formatoFecha)
	for _, f := range fechas {
		if f > hoyTxt {
			continue // un día futuro se guarda y se lista, pero no cuenta hasta que llega
		}
		n := datos[f]
		r.Total += n
		r.Dias++
		clave := f[:7]
		m, ok := porMes[clave]
		if !ok {
			m = &Mes{Mes: clave}
			porMes[clave] = m
			orden = append(orden, clave)
		}
		m.Total += n
		m.Dias++
		if m.MejorDia == "" || n > m.MejorValor {
			m.MejorDia, m.MejorValor = f, n
		}
	}
	if r.Dias > 0 {
		r.Promedio = redondear(float64(r.Total) / float64(r.Dias))
	}

	var prev *Mes
	for _, k := range orden {
		m := porMes[k]
		m.Promedio = redondear(float64(m.Total) / float64(m.Dias))
		if prev == nil {
			m.Tendencia = "inicio"
		} else {
			m.CambioPct, m.Tendencia = cambio(m.Promedio, prev.Promedio)
		}
		r.Meses = append(r.Meses, *m)
		prev = m
	}

	for i := len(fechas) - 1; i >= 0; i-- {
		r.Registros = append(r.Registros, Registro{fechas[i], datos[fechas[i]]})
	}

	// últimos 7 días (incluye hoy) vs. los 7 anteriores; promedio por día registrado
	prom := func(desde, hasta int) *float64 {
		suma, cnt := 0, 0
		for d := desde; d <= hasta; d++ {
			f := hoy.AddDate(0, 0, -d).Format(formatoFecha)
			if n, ok := datos[f]; ok {
				suma += n
				cnt++
			}
		}
		if cnt == 0 {
			return nil
		}
		v := redondear(float64(suma) / float64(cnt))
		return &v
	}
	r.Semana.Ultimos7 = prom(0, 6)
	r.Semana.Previos7 = prom(7, 13)
	if r.Semana.Ultimos7 != nil && r.Semana.Previos7 != nil {
		r.Semana.CambioPct, r.Semana.Tendencia = cambio(*r.Semana.Ultimos7, *r.Semana.Previos7)
	} else {
		r.Semana.Tendencia = "sin datos"
	}
	return r
}

// ---------- HTTP ----------

func responderJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func errorJSON(w http.ResponseWriter, code int, msg string) {
	responderJSON(w, code, map[string]string{"error": msg})
}

// validarFecha acepta cualquier día con formato AAAA-MM-DD, también futuros
// (las estadísticas solo cuentan hasta hoy; ver calcular).
func validarFecha(f string) string {
	if _, err := time.Parse(formatoFecha, f); err != nil {
		return "fecha inválida, use AAAA-MM-DD"
	}
	return ""
}

// versionPagina sube cuando la página cambia cómo guarda; una pestaña que no la envía es una versión vieja.
const versionPagina = "4"

// anotar deja en el registro cada cambio y qué pestaña lo hizo, para rastrear sobrescrituras.
func anotar(r *http.Request, formato string, args ...any) {
	origen := "pestaña " + r.Header.Get("X-Pestana")
	if v := r.Header.Get("X-Version"); v != versionPagina {
		origen = "PESTAÑA CON VERSIÓN VIEJA de la página (recárgala)"
	}
	log.Printf("%s — %s", fmt.Sprintf(formato, args...), origen)
}

func temaValido(tema string) bool {
	return tema == "claro" || tema == "oscuro"
}

func main() {
	dirExe := "."
	if exe, err := os.Executable(); err == nil {
		dirExe = filepath.Dir(exe)
	}
	escritorio := modoEscritorio == "si"
	dirDatos := dirExe
	if escritorio {
		var err error
		dirDatos, err = directorioEscritorio()
		if err != nil {
			mostrarErrorEscritorio(err)
			os.Exit(1)
		}
	}
	rutaDatos := flag.String("data", filepath.Join(dirDatos, "llamadas.json"), "archivo donde se guardan los datos")
	addr := flag.String("addr", direccionLocal, "dirección del servidor")
	flag.Parse()
	if escritorio {
		if err := iniciarEscritorio(*rutaDatos, *addr); err != nil {
			mostrarErrorEscritorio(err)
			os.Exit(1)
		}
		return
	}
	mux, err := prepararServidor(*rutaDatos)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Datos en: %s", *rutaDatos)
	log.Printf("Abre http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func prepararServidor(rutaDatos string) (*http.ServeMux, error) {
	almacen, err := abrirAlmacen(rutaDatos)
	if err != nil {
		return nil, err
	}
	rutaTema := rutaDatos + ".tema"
	temaEnDisco, _ := os.ReadFile(rutaTema)
	temaGuardado := string(temaEnDisco)
	if !temaValido(temaGuardado) {
		temaGuardado = ""
	}
	var muTema sync.Mutex

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		b, _ := static.ReadFile("index.html")
		muTema.Lock()
		tema := temaGuardado
		muTema.Unlock()
		if tema != "" {
			b = bytes.Replace(b, []byte(`data-tema-guardado=""`), []byte(`data-tema-guardado="`+tema+`"`), 1)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store") // siempre la página nueva tras recompilar
		w.Write(b)
	})
	mux.HandleFunc("GET /logo-contador.png", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, static, "logo-contador.png")
	})
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		http.ServeFileFS(w, r, static, "favicon.ico")
	})

	mux.HandleFunc("PUT /api/tema", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Tema    string `json:"tema"`
			Inicial bool   `json:"inicial"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&in); err != nil || !temaValido(in.Tema) {
			errorJSON(w, http.StatusBadRequest, "elige el modo claro u oscuro")
			return
		}
		muTema.Lock()
		defer muTema.Unlock()
		if in.Tema != temaGuardado && (!in.Inicial || temaGuardado == "") {
			if err := guardarEnDisco(rutaTema, []byte(in.Tema)); err != nil {
				log.Printf("no se pudo guardar el tema: %v", err)
				errorJSON(w, http.StatusInternalServerError, "no se pudo guardar el tema")
				return
			}
			temaGuardado = in.Tema
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /api/resumen", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, calcular(almacen.copia(), time.Now()))
	})

	mux.HandleFunc("POST /api/registro", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Fecha    string `json:"fecha"`
			Llamadas *int   `json:"llamadas"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in); err != nil {
			errorJSON(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		if msg := validarFecha(in.Fecha); msg != "" {
			errorJSON(w, http.StatusBadRequest, msg)
			return
		}
		if in.Llamadas == nil || *in.Llamadas < 0 || *in.Llamadas > 100000 {
			errorJSON(w, http.StatusBadRequest, "la cantidad de llamadas debe ser un entero entre 0 y 100000")
			return
		}
		if err := almacen.fijar(in.Fecha, *in.Llamadas); err != nil {
			errorJSON(w, http.StatusInternalServerError, "no se pudo guardar: "+err.Error())
			return
		}
		anotar(r, "guardó %s = %d", in.Fecha, *in.Llamadas)
		responderJSON(w, http.StatusOK, calcular(almacen.copia(), time.Now()))
	})

	mux.HandleFunc("GET /api/exportar", manejarExportar(almacen))

	mux.HandleFunc("POST /api/sumar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Fecha string `json:"fecha"`
			Delta int    `json:"delta"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in); err != nil {
			errorJSON(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		if msg := validarFecha(in.Fecha); msg != "" {
			errorJSON(w, http.StatusBadRequest, msg)
			return
		}
		if in.Delta == 0 || in.Delta > 100000 || in.Delta < -100000 {
			errorJSON(w, http.StatusBadRequest, "la suma debe ser un entero distinto de 0, entre -100000 y 100000")
			return
		}
		n, err := almacen.sumar(in.Fecha, in.Delta)
		if err != nil {
			errorJSON(w, http.StatusInternalServerError, "no se pudo guardar: "+err.Error())
			return
		}
		anotar(r, "sumó %+d a %s → %d", in.Delta, in.Fecha, n)
		responderJSON(w, http.StatusOK, calcular(almacen.copia(), time.Now()))
	})

	mux.HandleFunc("DELETE /api/registro/{fecha}", func(w http.ResponseWriter, r *http.Request) {
		f := r.PathValue("fecha")
		if _, err := time.Parse(formatoFecha, f); err != nil {
			errorJSON(w, http.StatusBadRequest, "fecha inválida")
			return
		}
		if err := almacen.borrar(f); err != nil {
			errorJSON(w, http.StatusInternalServerError, "no se pudo borrar: "+err.Error())
			return
		}
		anotar(r, "borró %s", f)
		responderJSON(w, http.StatusOK, calcular(almacen.copia(), time.Now()))
	})

	return mux, nil
}
