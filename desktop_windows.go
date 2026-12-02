package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

const tituloVentana = "Call Counter"

func directorioEscritorio() (string, error) {
	dir := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("Windows no indicó una carpeta local válida para guardar las llamadas")
	}
	return filepath.Join(dir, "Call Counter"), nil
}

func iniciarEscritorio(rutaDatos, direccion string) error {
	rutaDatos, err := filepath.Abs(rutaDatos)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(rutaDatos), 0o700); err != nil {
		return fmt.Errorf("no se pudo abrir la carpeta de datos: %w", err)
	}
	// Un solo proceso puede escribir cada archivo, incluso si se abre dos veces el acceso directo.
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ToLower(rutaDatos))))
	mutex, existe, err := reservarInstancia(id)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(mutex)

	rutaPuerto := rutaDatos + ".puerto"
	if existe {
		return abrirInstanciaExistente(rutaPuerto, id)
	}
	mux, err := prepararServidor(rutaDatos)
	if err != nil {
		return err
	}
	listener, err := escucharLocal(direccion)
	if err != nil {
		return fmt.Errorf("no se pudo iniciar el contador: %w", err)
	}
	defer listener.Close()

	versionWebView, err := webviewloader.GetInstalledVersion()
	if err != nil || versionWebView == "" {
		return errors.New("No se encontró Microsoft WebView2. Ejecuta de nuevo el instalador de Call Counter para instalarlo")
	}
	if archivo, err := os.OpenFile(filepath.Join(filepath.Dir(rutaDatos), "call-counter.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600); err == nil {
		defer archivo.Close()
		log.SetOutput(archivo)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	vista := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(filepath.Dir(rutaDatos), "webview"),
		WindowOptions: webview2.WindowOptions{
			Title: tituloVentana, Width: 1120, Height: 760, Center: true, IconId: 1,
		},
	})
	if vista == nil {
		return errors.New("No se pudo crear la ventana de Call Counter")
	}
	defer vista.Destroy()
	vista.SetSize(420, 440, webview2.HintMin)
	hwnd := uintptr(vista.Window())
	if err := prepararMarco(vista, hwnd); err != nil {
		log.Printf("se usará la barra de título de Windows: %v", err)
	}
	mux.HandleFunc("GET /api/instancia", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Call-Counter-Ventana", strconv.FormatUint(uint64(hwnd), 10))
		io.WriteString(w, id)
	})

	puerto := listener.Addr().(*net.TCPAddr).Port
	if err := guardarEnDisco(rutaPuerto, []byte(strconv.Itoa(puerto))); err != nil {
		return fmt.Errorf("no se pudo guardar el puerto de la aplicación: %w", err)
	}
	defer os.Remove(rutaPuerto)

	servidor := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	defer servidor.Close()
	termino := make(chan error, 1)
	go func() {
		err := servidor.Serve(listener)
		termino <- err
		if !errors.Is(err, http.ErrServerClosed) {
			vista.Destroy()
		}
	}()
	vista.Navigate(urlLocal(puerto))
	vista.Run()
	ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelar()
	if err := servidor.Shutdown(ctx); err != nil {
		return err
	}
	if err := <-termino; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func escucharLocal(direccion string) (net.Listener, error) {
	host, _, err := net.SplitHostPort(direccion)
	if err != nil || host != "127.0.0.1" {
		return nil, fmt.Errorf("usa una dirección local del tipo 127.0.0.1:8080")
	}
	listener, err := net.Listen("tcp4", direccion)
	if err != nil && direccion == direccionLocal {
		return net.Listen("tcp4", "127.0.0.1:0")
	}
	return listener, err
}

func urlLocal(puerto int) string {
	return "http://127.0.0.1:" + strconv.Itoa(puerto) + "/"
}

func abrirInstanciaExistente(rutaPuerto, id string) error {
	cliente := &http.Client{
		Timeout: 250 * time.Millisecond,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	defer cliente.CloseIdleConnections()
	for hasta := time.Now().Add(12 * time.Second); time.Now().Before(hasta); time.Sleep(80 * time.Millisecond) {
		b, err := os.ReadFile(rutaPuerto)
		puerto, errPuerto := strconv.Atoi(string(b))
		if err != nil || errPuerto != nil || puerto < 1 || puerto > 65535 {
			continue
		}
		url := urlLocal(puerto)
		r, err := cliente.Get(url + "api/instancia")
		if err != nil {
			continue
		}
		cuerpo, err := io.ReadAll(io.LimitReader(r.Body, int64(len(id)+1)))
		r.Body.Close()
		if err == nil && r.StatusCode == http.StatusOK && string(cuerpo) == id {
			hwnd, err := strconv.ParseUint(r.Header.Get("X-Call-Counter-Ventana"), 10, 64)
			if err == nil && restaurarVentana(uintptr(hwnd)) {
				return nil
			}
		}
	}
	return fmt.Errorf("Call Counter sigue iniciando o no responde. Vuelve a intentar desde el acceso directo")
}

var (
	createMutexW        = windows.NewLazySystemDLL("kernel32.dll").NewProc("CreateMutexW")
	user32              = windows.NewLazySystemDLL("user32.dll")
	getWindowTextW      = user32.NewProc("GetWindowTextW")
	showWindowAsync     = user32.NewProc("ShowWindowAsync")
	isIconic            = user32.NewProc("IsIconic")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
)

func reservarInstancia(id string) (syscall.Handle, bool, error) {
	nombre, _ := syscall.UTF16PtrFromString(`Local\CallCounter-` + id)
	h, _, err := createMutexW.Call(0, 0, uintptr(unsafe.Pointer(nombre)))
	if h == 0 {
		return 0, false, fmt.Errorf("no se pudo iniciar una instancia de Call Counter: %w", err)
	}
	return syscall.Handle(h), err == syscall.ERROR_ALREADY_EXISTS, nil
}

func restaurarVentana(hwnd uintptr) bool {
	var titulo [128]uint16
	getWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&titulo[0])), uintptr(len(titulo)))
	if syscall.UTF16ToString(titulo[:]) != tituloVentana {
		return false
	}
	if minimizada, _, _ := isIconic.Call(hwnd); minimizada != 0 {
		showWindowAsync.Call(hwnd, windows.SW_RESTORE)
	}
	setForegroundWindow.Call(hwnd)
	return true
}

func mostrarErrorEscritorio(err error) {
	mensaje, _ := syscall.UTF16PtrFromString(err.Error())
	titulo, _ := syscall.UTF16PtrFromString(tituloVentana)
	windows.MessageBox(0, mensaje, titulo, windows.MB_OK|windows.MB_ICONERROR)
}
