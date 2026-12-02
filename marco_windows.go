package main

import (
	"fmt"
	"unsafe"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

const (
	wmClose      = 0x0010
	wmNCCalcSize = 0x0083

	smCySizeFrame    = 33
	smCxPaddedBorder = 92

	swpFrameChanged = 0x0020
	swpNoMove       = 0x0002
	swpNoSize       = 0x0001
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010

	dwmUseDarkMode = 20
)

var (
	comctl32              = windows.NewLazySystemDLL("comctl32.dll")
	setWindowSubclass     = comctl32.NewProc("SetWindowSubclass")
	defSubclassProc       = comctl32.NewProc("DefSubclassProc")
	setWindowPos          = user32.NewProc("SetWindowPos")
	getWindowRect         = user32.NewProc("GetWindowRect")
	getDpiForWindow       = user32.NewProc("GetDpiForWindow")
	getSystemMetricsDPI   = user32.NewProc("GetSystemMetricsForDpi")
	isZoomed              = user32.NewProc("IsZoomed")
	showWindow            = user32.NewProc("ShowWindow")
	postMessage           = user32.NewProc("PostMessageW")
	dwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

func prepararMarco(vista webview2.WebView, hwnd uintptr) error {
	var origen windows.Rect
	if err := vista.Bind("ventanaApp", func(accion string, delta [2]int32) bool {
		switch accion {
		case "iniciar-movimiento":
			getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&origen)))
		case "mover":
			if !maximizada(hwnd) {
				x, y := origen.Left+delta[0], origen.Top+delta[1]
				setWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
			}
		case "minimizar":
			showWindow.Call(hwnd, windows.SW_MINIMIZE)
		case "maximizar":
			modo := windows.SW_MAXIMIZE
			if maximizada(hwnd) {
				modo = windows.SW_RESTORE
			}
			showWindow.Call(hwnd, uintptr(modo))
		case "cerrar":
			postMessage.Call(hwnd, wmClose, 0, 0)
		case "claro", "oscuro":
			var oscuro int32
			if accion == "oscuro" {
				oscuro = 1
			}
			dwmSetWindowAttribute.Call(hwnd, dwmUseDarkMode, uintptr(unsafe.Pointer(&oscuro)), unsafe.Sizeof(oscuro))
		}
		return maximizada(hwnd)
	}); err != nil {
		return err
	}

	callback := windows.NewCallback(procedimientoMarco)
	if ok, _, err := setWindowSubclass.Call(hwnd, callback, 1, 0); ok == 0 {
		return fmt.Errorf("no se pudo preparar el marco: %w", err)
	}
	setWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpFrameChanged|swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate)
	vista.Init("window.marcoCallCounter = true")
	return nil
}

func procedimientoMarco(hwnd, msg, wp, lp, id, datos uintptr) uintptr {
	if msg == wmNCCalcSize && lp != 0 {
		// RECT es también el primer campo de NCCALCSIZE_PARAMS cuando wp es TRUE.
		direccion := *(*unsafe.Pointer)(unsafe.Pointer(&lp))
		cliente := (*windows.Rect)(direccion)
		arriba := cliente.Top
		resultado, _, _ := defSubclassProc.Call(hwnd, msg, wp, lp)

		// Conserva los bordes de ajuste y el área útil al maximizar, quitando solo la barra de título.
		dpi, _, _ := getDpiForWindow.Call(hwnd)
		marco, _, _ := getSystemMetricsDPI.Call(smCySizeFrame, dpi)
		borde, _, _ := getSystemMetricsDPI.Call(smCxPaddedBorder, dpi)
		cliente.Top = arriba + int32(marco+borde)
		return resultado
	}
	resultado, _, _ := defSubclassProc.Call(hwnd, msg, wp, lp)
	return resultado
}

func maximizada(hwnd uintptr) bool {
	estado, _, _ := isZoomed.Call(hwnd)
	return estado != 0
}
