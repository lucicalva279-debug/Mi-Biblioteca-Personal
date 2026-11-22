package catalogo

import (
	"fmt"
	"slices"
	"strings"

	"mi-biblioteca-personal/internal/lectura"
)

// Biblioteca guarda todos los libros y audiolibros registrados.
// Reemplaza a las tres listas sueltas (titulos, autores y estados) de la entrega 1:
// ahora cada elemento es un Contenido completo, y ya no hay que cuidar que tres
// listas queden alineadas.
//
// Uso un slice ([]Contenido) y no un map porque el orden importa: los libros se
// muestran en el orden en que se registraron. Tampoco guardo un map por título:
// si se cambiara un título con SetTitulo, el map quedaría desactualizado y tendría
// dos estructuras que sincronizar. Con un solo slice no hay nada que sincronizar,
// y para una biblioteca personal buscar recorriendo la lista es más que suficiente.
// El map sí aparece en Resumen(), donde se consulta por clave (el estado).
//
// El campo contenidos no es exportado: solo se cambia con Agregar y Eliminar,
// que validan antes de modificar.
type Biblioteca struct {
	contenidos []Contenido
}

// NewBiblioteca crea una biblioteca vacía y lista para usar.
// Devuelve un puntero porque todos los métodos modifican o comparten la misma colección.
func NewBiblioteca() *Biblioteca {
	return &Biblioteca{contenidos: []Contenido{}}
}

// Agregar registra un libro o audiolibro. Es la versión como método de AgregarLibro
// de la entrega 1. Devuelve ErrDuplicado si ya hay uno con el mismo título
// (sin importar mayúsculas) y ErrDatosInvalidos si se le pasa un valor vacío.
//
// Todos los métodos de Biblioteca usan receptor de puntero, incluso los que solo
// leen. Es a propósito: Biblioteca contiene un slice, y si se copiara por valor
// la copia tendría su propio encabezado del slice; un Agregar sobre la copia no se
// vería en la original. Con puntero siempre se trabaja con una sola biblioteca.
func (b *Biblioteca) Agregar(c Contenido) error {
	if c == nil {
		return fmt.Errorf("%w: no se puede agregar un libro vacío", ErrDatosInvalidos)
	}
	if b.indiceDe(c.Titulo()) != -1 {
		return fmt.Errorf("%w: %q", ErrDuplicado, c.Titulo())
	}
	b.contenidos = append(b.contenidos, c)
	return nil
}

// Buscar devuelve el libro con ese título (sin importar mayúsculas), o ErrNoEncontrado.
// Es la versión como método de BuscarLibro. Antes devolvía un índice (y -1 si no
// existía); ahora devuelve el libro mismo y un error, que es la forma de Go de avisar que algo falló.
func (b *Biblioteca) Buscar(titulo string) (Contenido, error) {
	i := b.indiceDe(titulo)
	if i == -1 {
		return nil, fmt.Errorf("%w: %q", ErrNoEncontrado, titulo)
	}
	return b.contenidos[i], nil
}

// Eliminar quita el libro con ese título. Devuelve ErrNoEncontrado si no existe.
// Es la versión como método de EliminarLibro. Ya no hay que borrar la misma
// posición en tres listas: se quita un solo elemento del slice.
func (b *Biblioteca) Eliminar(titulo string) error {
	i := b.indiceDe(titulo)
	if i == -1 {
		return fmt.Errorf("%w: %q", ErrNoEncontrado, titulo)
	}
	// slices.Delete saca el elemento de la posición i y junta el resto.
	// Hace lo mismo que el truco append(lista[:i], lista[i+1:]...) de la entrega 1.
	b.contenidos = slices.Delete(b.contenidos, i, i+1)
	return nil
}

// Listar devuelve una línea por cada libro, en el orden en que se registraron.
// Es la versión como método de ListarLibros. Llama a Descripcion() de cada
// elemento sin saber si es Libro o Audiolibro: eso es el polimorfismo.
func (b *Biblioteca) Listar() []string {
	var lineas []string
	for _, c := range b.contenidos {
		lineas = append(lineas, c.Descripcion())
	}
	return lineas
}

// PorEstado devuelve "título - autor" de los libros que están en ese estado.
// Es la versión como método de ConsultarPorEstado. Devuelve ErrEstadoInvalido si
// el estado no existe; antes esa validación la hacía el menú, ahora la hace el método.
func (b *Biblioteca) PorEstado(estado lectura.Estado) ([]string, error) {
	if !estado.EsValido() {
		return nil, fmt.Errorf("%w: %q", lectura.ErrEstadoInvalido, estado)
	}
	var resultado []string
	for _, c := range b.contenidos {
		if c.Estado() == estado {
			resultado = append(resultado, c.Titulo()+" - "+c.Autor())
		}
	}
	return resultado, nil
}

// ContarPorEstado devuelve cuántos libros están en ese estado.
// Es la versión como método de ContarPorEstado. Devuelve ErrEstadoInvalido si el estado no existe.
func (b *Biblioteca) ContarPorEstado(estado lectura.Estado) (int, error) {
	if !estado.EsValido() {
		return 0, fmt.Errorf("%w: %q", lectura.ErrEstadoInvalido, estado)
	}
	return b.Resumen()[estado], nil
}

// Resumen devuelve cuántos libros hay en cada estado.
// Uso un map porque aquí sí se consulta por clave: resumen[lectura.Leyendo].
// Se calcula cada vez a partir del slice, así nunca queda desactualizado.
// Los tres estados siempre aparecen, aunque tengan 0 libros.
func (b *Biblioteca) Resumen() map[lectura.Estado]int {
	resumen := make(map[lectura.Estado]int)
	for _, e := range lectura.Todos() {
		resumen[e] = 0
	}
	for _, c := range b.contenidos {
		resumen[c.Estado()]++
	}
	return resumen
}

// Total devuelve cuántos libros hay registrados.
func (b *Biblioteca) Total() int {
	return len(b.contenidos)
}

// indiceDe devuelve la posición del libro con ese título, o -1 si no está.
// No es exportada: es un detalle interno que ya no necesita conocer el menú
// (en la entrega 1 el menú recibía el índice y lo pasaba de una función a otra).
// Compara sin importar mayúsculas ni espacios sobrantes.
func (b *Biblioteca) indiceDe(titulo string) int {
	titulo = strings.TrimSpace(titulo)
	for i, c := range b.contenidos {
		if strings.EqualFold(c.Titulo(), titulo) {
			return i
		}
	}
	return -1
}
