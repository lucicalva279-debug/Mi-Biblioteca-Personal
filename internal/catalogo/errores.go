package catalogo

import "errors"

// Errores del catálogo. Son variables exportadas ("centinelas") para que quien
// llame a una función pueda comprobar qué pasó con errors.Is, en lugar de
// comparar textos, que es frágil.
var (
	// ErrDatosInvalidos se devuelve cuando falta un dato obligatorio o tiene un valor imposible
	// (título vacío, páginas en 0, etc.).
	ErrDatosInvalidos = errors.New("datos inválidos")

	// ErrDuplicado se devuelve al agregar un libro cuyo título ya está registrado.
	ErrDuplicado = errors.New("ya existe un libro con ese título")

	// ErrNoEncontrado se devuelve cuando se busca o se elimina un libro que no existe.
	ErrNoEncontrado = errors.New("el libro no existe")
)
