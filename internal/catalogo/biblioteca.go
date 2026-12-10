package catalogo

import (
	"fmt"
	"slices"
	"strings"
	"sync"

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
//
// CONCURRENCIA (entrega 3): en el servidor web cada solicitud corre en su propia
// goroutine, así que varias pueden tocar la misma Biblioteca al mismo tiempo.
// Para que no se corrompan los datos, el campo mu es un candado de lectura/escritura:
//   - los métodos que solo LEEN usan RLock (muchos pueden leer a la vez);
//   - los que MODIFICAN usan Lock (entra uno solo y los demás esperan).
//
// Elegí RWMutex y no Mutex porque en una biblioteca se consulta mucho más de lo que se modifica.
// El candado vive dentro de Biblioteca (no en la API) para que la protección
// viaje con los datos: cualquiera que use la Biblioteca queda protegido sin acordarse de nada.
// Por eso Biblioteca siempre se usa por puntero: copiarla copiaría el candado.
type Biblioteca struct {
	mu         sync.RWMutex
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
	b.mu.Lock() // escribe: entra una sola goroutine a la vez
	defer b.mu.Unlock()
	// La revisión de duplicado y el append van dentro del MISMO candado. Si el
	// candado se soltara entre las dos cosas, dos solicitudes con el mismo título
	// podrían pasar la revisión a la vez y quedar duplicadas.
	if b.indiceDe(c.Titulo()) != -1 {
		return fmt.Errorf("%w: %q", ErrDuplicado, c.Titulo())
	}
	b.contenidos = append(b.contenidos, c)
	return nil
}

// Buscar devuelve el libro con ese título (sin importar mayúsculas), o ErrNoEncontrado.
// Es la versión como método de BuscarLibro. Antes devolvía un índice (y -1 si no
// existía); ahora devuelve el libro mismo y un error, que es la forma de Go de avisar que algo falló.
//
// Ojo: devuelve el elemento guardado, no una copia. Es seguro para el menú (que atiende
// a una persona a la vez); la API web no lo usa para modificar, usa FichaDe, CambiarEstado y Editar.
func (b *Biblioteca) Buscar(titulo string) (Contenido, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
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
	b.mu.Lock()
	defer b.mu.Unlock()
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
	b.mu.RLock()
	defer b.mu.RUnlock()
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
	b.mu.RLock()
	defer b.mu.RUnlock()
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
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.resumenSinCandado()[estado], nil
}

// Resumen devuelve cuántos libros hay en cada estado.
// Uso un map porque aquí sí se consulta por clave: resumen[lectura.Leyendo].
// Se calcula cada vez a partir del slice, así nunca queda desactualizado.
// Los tres estados siempre aparecen, aunque tengan 0 libros.
func (b *Biblioteca) Resumen() map[lectura.Estado]int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.resumenSinCandado()
}

// resumenSinCandado hace el cálculo de Resumen pero NO pide el candado: quien la
// llame ya debe tenerlo. Existe porque ContarPorEstado necesita el resumen y,
// si llamara a Resumen estando ya dentro del candado, pediría el RLock dos veces
// (si en medio llega un escritor, las dos goroutines se esperan y el programa se congela).
func (b *Biblioteca) resumenSinCandado() map[lectura.Estado]int {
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
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.contenidos)
}

// indiceDe devuelve la posición del libro con ese título, o -1 si no está.
// No pide el candado: quien la llama ya lo tiene (Lock o RLock).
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

// Ficha es una copia de los datos de un libro o audiolibro en un instante.
// La API web trabaja con Fichas y no con el Contenido guardado: la Ficha se arma
// DENTRO del candado, y después de soltarlo nadie más la modifica. Si la API
// leyera los datos directamente del Contenido, otra solicitud podría cambiarlos
// justo en ese momento (una "condición de carrera").
// Ficha no tiene etiquetas json: catalogo no sabe nada de la web; de eso se encarga el paquete api.
type Ficha struct {
	Tipo        string
	Titulo      string
	Autor       string
	Estado      lectura.Estado
	Paginas     int // solo para Libro; 0 en un Audiolibro
	Minutos     int // solo para Audiolibro; 0 en un Libro
	Descripcion string
}

// fichaDe copia los datos de un Contenido. No pide el candado: quien la llama ya lo tiene.
// El type switch está aquí, en un solo lugar, porque Paginas y Minutos no son parte
// de la interfaz (no todos los contenidos los tienen). Listar sigue siendo polimórfico.
func fichaDe(c Contenido) Ficha {
	f := Ficha{
		Tipo:        c.Tipo(),
		Titulo:      c.Titulo(),
		Autor:       c.Autor(),
		Estado:      c.Estado(),
		Descripcion: c.Descripcion(),
	}
	switch v := c.(type) {
	case *Libro:
		f.Paginas = v.Paginas()
	case *Audiolibro:
		f.Minutos = v.Minutos()
	}
	return f
}

// NuevaFicha copia los datos de un contenido que TODAVÍA NO está en la biblioteca
// (por ejemplo, el que la API acaba de crear). Sin candado: solo es segura con un
// contenido que ninguna otra goroutine conoce todavía. Para los que ya están
// guardados se usan FichaDe, Fichas o FichasPorEstado.
func NuevaFicha(c Contenido) Ficha { return fichaDe(c) }

// Fichas devuelve una copia de los datos de todos los contenidos, en orden de registro.
func (b *Biblioteca) Fichas() []Ficha {
	b.mu.RLock()
	defer b.mu.RUnlock()
	fichas := make([]Ficha, 0, len(b.contenidos))
	for _, c := range b.contenidos {
		fichas = append(fichas, fichaDe(c))
	}
	return fichas
}

// FichasPorEstado devuelve las fichas de los contenidos que están en ese estado.
// Devuelve ErrEstadoInvalido si el estado no existe.
func (b *Biblioteca) FichasPorEstado(estado lectura.Estado) ([]Ficha, error) {
	if !estado.EsValido() {
		return nil, fmt.Errorf("%w: %q", lectura.ErrEstadoInvalido, estado)
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	fichas := []Ficha{}
	for _, c := range b.contenidos {
		if c.Estado() == estado {
			fichas = append(fichas, fichaDe(c))
		}
	}
	return fichas, nil
}

// FichaDe devuelve la ficha del contenido con ese título, o ErrNoEncontrado.
func (b *Biblioteca) FichaDe(titulo string) (Ficha, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	i := b.indiceDe(titulo)
	if i == -1 {
		return Ficha{}, fmt.Errorf("%w: %q", ErrNoEncontrado, titulo)
	}
	return fichaDe(b.contenidos[i]), nil
}

// CambiarEstado cambia el estado de lectura del contenido con ese título y devuelve
// su ficha ya actualizada. Buscar y cambiar ocurren dentro del mismo candado: así
// nadie puede eliminar el libro en medio. Devuelve ErrNoEncontrado o ErrEstadoInvalido.
func (b *Biblioteca) CambiarEstado(titulo string, nuevo lectura.Estado) (Ficha, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	i := b.indiceDe(titulo)
	if i == -1 {
		return Ficha{}, fmt.Errorf("%w: %q", ErrNoEncontrado, titulo)
	}
	if err := b.contenidos[i].SetEstado(nuevo); err != nil {
		return Ficha{}, err
	}
	return fichaDe(b.contenidos[i]), nil
}

// Editar busca el contenido con ese título y le aplica la función cambios mientras
// tiene el candado de escritura. Sirve para modificar varios campos (autor, páginas...)
// como una sola operación sin que otra solicitud se meta en medio.
// Devuelve la ficha ya actualizada, ErrNoEncontrado, o el error que devuelva cambios.
func (b *Biblioteca) Editar(titulo string, cambios func(Contenido) error) (Ficha, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	i := b.indiceDe(titulo)
	if i == -1 {
		return Ficha{}, fmt.Errorf("%w: %q", ErrNoEncontrado, titulo)
	}
	if err := cambios(b.contenidos[i]); err != nil {
		return Ficha{}, err
	}
	return fichaDe(b.contenidos[i]), nil
}
