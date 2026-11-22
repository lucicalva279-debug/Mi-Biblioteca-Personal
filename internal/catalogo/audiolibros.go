package catalogo

import "fmt"

// Audiolibro es un libro que se escucha. En lugar de páginas tiene una duración en minutos.
// Es la segunda implementación de la interfaz Contenido (la primera es Libro).
// Igual que Libro, incrusta a Obra para reutilizar título, autor y estado.
type Audiolibro struct {
	Obra
	minutos int
}

// NewAudiolibro es el constructor de Audiolibro. Valida los datos y devuelve el
// audiolibro con estado Pendiente, o nil y un error si algo está mal.
func NewAudiolibro(titulo, autor string, minutos int) (*Audiolibro, error) {
	obra, err := newObra(titulo, autor)
	if err != nil {
		return nil, err
	}
	a := &Audiolibro{Obra: obra}
	if err := a.SetMinutos(minutos); err != nil {
		return nil, err
	}
	return a, nil
}

// Minutos devuelve la duración total en minutos. Receptor de valor: solo lee.
func (a Audiolibro) Minutos() int { return a.minutos }

// SetMinutos cambia la duración. Debe ser mayor que 0.
// Receptor de puntero porque modifica el audiolibro.
func (a *Audiolibro) SetMinutos(minutos int) error {
	if minutos <= 0 {
		return fmt.Errorf("%w: la duración debe ser mayor a 0 minutos", ErrDatosInvalidos)
	}
	a.minutos = minutos
	return nil
}

// Tipo devuelve "Audiolibro". Es parte de la interfaz Contenido.
func (a Audiolibro) Tipo() string { return "Audiolibro" }

// Descripcion arma la línea con los datos del audiolibro. Muestra la duración en
// horas y minutos (por ejemplo, 90 minutos se ve como "1 h 30 min"), que es más
// fácil de leer que un número grande de minutos.
func (a Audiolibro) Descripcion() string {
	return fmt.Sprintf("Audiolibro: %s - %s - %s (%d h %02d min)",
		a.Titulo(), a.Autor(), a.Estado(), a.minutos/60, a.minutos%60)
}
