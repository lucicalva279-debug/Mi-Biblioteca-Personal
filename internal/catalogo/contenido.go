// Package catalogo administra los libros de la biblioteca personal.
//
// Tiene la interfaz Contenido, los tipos que la cumplen (Libro y Audiolibro),
// la parte común de ambos (Obra) y la colección que los guarda (Biblioteca).
package catalogo

import "mi-biblioteca-personal/internal/lectura"

// Contenido es lo que puede guardar la biblioteca: cualquier cosa que se pueda leer
// o escuchar y que tenga título, autor y estado de lectura.
//
// Decidí usar una interfaz aquí porque Libro y Audiolibro se comportan distinto
// en Descripcion() y Tipo(), pero la Biblioteca los trata igual. Así puede guardar
// los dos en un solo slice ([]Contenido) y llamar a sus métodos sin preguntar
// qué tipo es cada uno. Eso se llama polimorfismo.
//
// La interfaz es pequeña a propósito: solo tiene lo que la Biblioteca, el menú y la
// API web necesitan. Incluye SetAutor (la API permite corregir el autor) pero no
// SetTitulo: cambiar el título obligaría a revisar duplicados, y ningún servicio lo pide.
type Contenido interface {
	// Titulo devuelve el título.
	Titulo() string
	// Autor devuelve el autor.
	Autor() string
	// Estado devuelve el estado de lectura actual.
	Estado() lectura.Estado
	// SetAutor cambia el autor. Devuelve error si queda vacío.
	SetAutor(autor string) error
	// SetEstado cambia el estado de lectura. Devuelve error si el estado no es válido.
	SetEstado(nuevo lectura.Estado) error
	// Tipo devuelve "Libro" o "Audiolibro".
	Tipo() string
	// Descripcion devuelve una línea con todos los datos. Cada tipo la arma distinto.
	Descripcion() string
}

// Estas dos líneas son una comprobación del compilador: si Libro o Audiolibro
// dejaran de cumplir la interfaz Contenido, el proyecto no compilaría y el error
// aparecería aquí, no escondido en otra parte. Se usa *Libro (puntero) porque
// SetEstado tiene receptor puntero.
var (
	_ Contenido = (*Libro)(nil)
	_ Contenido = (*Audiolibro)(nil)
)
