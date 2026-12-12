// Package lectura define el estado de lectura de un libro:
// Pendiente, Leyendo o Terminado.
//
// En la entrega 1 este paquete tenía funciones sueltas (ValidarEstado, etc.).
// Ahora el estado es un tipo propio (Estado) con sus propios métodos.
package lectura

import (
	"errors"
	"fmt"
	"strings"
)

// Estado es el estado de lectura de un libro.
// Es un string con nombre propio para que el compilador no deje mezclarlo
// por accidente con cualquier otro texto (por ejemplo, con un título).
type Estado string

// Los tres estados válidos. Son constantes para no escribir los textos a mano
// en cada lugar y evitar errores de ortografía.
const (
	Pendiente Estado = "Pendiente"
	Leyendo   Estado = "Leyendo"
	Terminado Estado = "Terminado"
)

// ErrEstadoInvalido se devuelve cuando el estado no es Pendiente, Leyendo ni Terminado.
// Es una variable exportada para que otros paquetes puedan comprobarla con errors.Is.
var ErrEstadoInvalido = errors.New("el estado ingresado no es válido")

// Todos devuelve los estados válidos, en orden.
// Devuelve un slice porque el orden importa: así el menú y el resumen siempre
// muestran Pendiente, Leyendo y Terminado en el mismo orden.
func Todos() []Estado {
	return []Estado{Pendiente, Leyendo, Terminado}
}

// EsValido indica si el estado es uno de los tres permitidos.
// Antes era la función suelta ValidarEstado; ahora es un método del propio Estado.
// Usa receptor de valor porque solo lee: no necesita cambiar nada.
func (e Estado) EsValido() bool {
	switch e {
	case Pendiente, Leyendo, Terminado:
		return true
	}
	return false
}

// String permite mostrar el estado con fmt.Println como un texto normal.
func (e Estado) String() string {
	return string(e)
}

// ParseEstado convierte el texto que escribe el usuario en un Estado.
// Acepta mayúsculas o minúsculas ("leyendo" también sirve).
// Si el texto no coincide con ninguno, devuelve ErrEstadoInvalido.
func ParseEstado(texto string) (Estado, error) {
	// Se quitan espacios y se pasa a minúsculas para comparar sin importar cómo escribió.
	limpio := strings.ToLower(strings.TrimSpace(texto))
	for _, e := range Todos() {
		if strings.ToLower(string(e)) == limpio {
			return e, nil
		}
	}
	// %w envuelve el error original: así quien lo reciba puede usar errors.Is.
	return "", fmt.Errorf("%w (opciones: Pendiente, Leyendo, Terminado)", ErrEstadoInvalido)
}
