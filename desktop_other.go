//go:build !windows

package main

import (
	"errors"
	"log"
)

func directorioEscritorio() (string, error) {
	return "", errors.New("el modo de escritorio está disponible en Windows")
}

func iniciarEscritorio(rutaDatos, direccion string) error {
	return errors.New("el modo de escritorio está disponible en Windows")
}

func mostrarErrorEscritorio(err error) {
	log.Print(err)
}
