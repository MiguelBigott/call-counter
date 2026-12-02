package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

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
	mux.HandleFunc("GET /api/instancia", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, id)
	})
	listener, err := escucharLocal(direccion)
	if err != nil {
		return fmt.Errorf("no se pudo iniciar el contador: %w", err)
	}
	defer listener.Close()
	puerto := listener.Addr().(*net.TCPAddr).Port
	if err := guardarEnDisco(rutaPuerto, []byte(strconv.Itoa(puerto))); err != nil {
		return fmt.Errorf("no se pudo guardar el puerto de la aplicación: %w", err)
	}
	defer os.Remove(rutaPuerto)

	servidor := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	defer servidor.Close()
	termino := make(chan error, 1)
	go func() { termino <- servidor.Serve(listener) }()
	url := urlLocal(puerto)
	if err := abrirNavegador(url); err != nil {
		mostrarErrorEscritorio(err)
	}
	return <-termino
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
	for hasta := time.Now().Add(4 * time.Second); time.Now().Before(hasta); time.Sleep(80 * time.Millisecond) {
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
			return abrirNavegador(url)
		}
	}
	return fmt.Errorf("Call Counter sigue iniciando o no responde. Vuelve a intentar desde el acceso directo")
}

var (
	createMutexW  = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW")
	shellExecuteW = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	messageBoxW   = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
)

func reservarInstancia(id string) (syscall.Handle, bool, error) {
	nombre, _ := syscall.UTF16PtrFromString(`Local\CallCounter-` + id)
	h, _, err := createMutexW.Call(0, 0, uintptr(unsafe.Pointer(nombre)))
	if h == 0 {
		return 0, false, fmt.Errorf("no se pudo iniciar una instancia de Call Counter: %w", err)
	}
	return syscall.Handle(h), err == syscall.ERROR_ALREADY_EXISTS, nil
}

func abrirNavegador(url string) error {
	accion, _ := syscall.UTF16PtrFromString("open")
	direccion, _ := syscall.UTF16PtrFromString(url)
	const SW_SHOWNORMAL = 1
	r, _, _ := shellExecuteW.Call(0, uintptr(unsafe.Pointer(accion)), uintptr(unsafe.Pointer(direccion)), 0, 0, SW_SHOWNORMAL)
	if r <= 32 {
		return fmt.Errorf("No se pudo abrir el navegador. Abre esta dirección:\n%s", url)
	}
	return nil
}

func mostrarErrorEscritorio(err error) {
	mensaje, _ := syscall.UTF16PtrFromString(err.Error())
	titulo, _ := syscall.UTF16PtrFromString("Call Counter")
	const MB_ICONERROR = 0x10
	messageBoxW.Call(0, uintptr(unsafe.Pointer(mensaje)), uintptr(unsafe.Pointer(titulo)), MB_ICONERROR)
}
