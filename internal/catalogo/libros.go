package catalogo

import "fmt"

// Libro es un libro en papel (o digital) con número de páginas.
// Incrusta a Obra, por eso ya tiene Titulo(), Autor(), Estado() y sus setters
// sin que yo tenga que escribirlos otra vez.
type Libro struct {
	Obra
	paginas int
}

// NewLibro es el constructor de Libro. Valida los datos y devuelve el libro ya
// listo para usar, con estado Pendiente. Si algo está mal devuelve nil y un error.
// Devuelve un puntero (*Libro) porque los métodos que modifican tienen receptor
// puntero y la Biblioteca debe guardar el mismo libro, no copias.
func NewLibro(titulo, autor string, paginas int) (*Libro, error) {
	obra, err := newObra(titulo, autor)
	if err != nil {
		return nil, err
	}
	l := &Libro{Obra: obra}
	if err := l.SetPaginas(paginas); err != nil {
		return nil, err
	}
	return l, nil
}

// Paginas devuelve el número de páginas. Receptor de valor: solo lee.
func (l Libro) Paginas() int { return l.paginas }

// SetPaginas cambia el número de páginas. Debe ser mayor que 0.
// Receptor de puntero porque modifica el libro.
func (l *Libro) SetPaginas(paginas int) error {
	if paginas <= 0 {
		return fmt.Errorf("%w: las páginas deben ser mayores a 0", ErrDatosInvalidos)
	}
	l.paginas = paginas
	return nil
}

// Tipo devuelve "Libro". Es parte de la interfaz Contenido.
func (l Libro) Tipo() string { return "Libro" }

// Descripcion arma la línea con los datos del libro. Es parte de la interfaz
// Contenido: Audiolibro tiene su propia versión, y esa diferencia es el polimorfismo.
func (l Libro) Descripcion() string {
	return fmt.Sprintf("Libro: %s - %s - %s (%d páginas)",
		l.Titulo(), l.Autor(), l.Estado(), l.paginas)
}
