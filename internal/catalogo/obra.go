package catalogo

import (
	"fmt"
	"strings"

	"mi-biblioteca-personal/internal/lectura"
)

// Obra reúne lo que tienen en común todos los tipos de libro: título, autor y estado.
// Libro y Audiolibro la incrustan, así no repito estos tres campos ni sus métodos.
//
// Los campos empiezan con minúscula (no exportados): desde otros paquetes no se
// pueden cambiar directamente, solo con los métodos de abajo. Así nadie puede dejar
// un libro con el título vacío o con un estado inventado.
type Obra struct {
	titulo string
	autor  string
	estado lectura.Estado
}

// newObra crea la parte común validando título y autor. No es exportada porque
// solo la usan NewLibro y NewAudiolibro.
// Reutiliza los setters para que la validación esté en un solo lugar: si cambia
// una regla, se cambia una vez y vale para el constructor y para los setters.
func newObra(titulo, autor string) (Obra, error) {
	// Todo libro nuevo empieza como Pendiente.
	o := Obra{estado: lectura.Pendiente}
	if err := o.SetTitulo(titulo); err != nil {
		return Obra{}, err
	}
	if err := o.SetAutor(autor); err != nil {
		return Obra{}, err
	}
	return o, nil
}

// Titulo devuelve el título.
// Receptor de VALOR: solo lee, no modifica nada, y Obra es pequeña, así que copiarla es barato.
func (o Obra) Titulo() string { return o.titulo }

// Autor devuelve el autor. Receptor de valor por la misma razón que Titulo.
func (o Obra) Autor() string { return o.autor }

// Estado devuelve el estado de lectura actual. Receptor de valor: solo lee.
func (o Obra) Estado() lectura.Estado { return o.estado }

// SetTitulo cambia el título. Quita los espacios sobrantes y devuelve error si queda vacío.
// Receptor de PUNTERO: necesita modificar la Obra original. Con receptor de valor
// cambiaría una copia y el cambio se perdería al terminar el método.
func (o *Obra) SetTitulo(titulo string) error {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return fmt.Errorf("%w: el título es obligatorio", ErrDatosInvalidos)
	}
	o.titulo = titulo
	return nil
}

// SetAutor cambia el autor. Valida igual que SetTitulo. Receptor de puntero porque modifica.
func (o *Obra) SetAutor(autor string) error {
	autor = strings.TrimSpace(autor)
	if autor == "" {
		return fmt.Errorf("%w: el autor es obligatorio", ErrDatosInvalidos)
	}
	o.autor = autor
	return nil
}

// SetEstado cambia el estado de lectura. Devuelve error si el estado no es válido.
// Es la versión como método de ActualizarEstado de la entrega 1. Receptor de puntero porque modifica.
func (o *Obra) SetEstado(nuevo lectura.Estado) error {
	if !nuevo.EsValido() {
		return fmt.Errorf("%w: %q", lectura.ErrEstadoInvalido, nuevo)
	}
	o.estado = nuevo
	return nil
}
