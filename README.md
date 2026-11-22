# Mi Biblioteca Personal

Programa en Go, para consola, que sirve para llevar el registro de mis libros y audiolibros: guardar su título y autor y saber cuáles están pendientes, cuáles estoy leyendo y cuáles ya terminé.

Proyecto del curso Programación Orientada a Objetos (Go).

- **Aprendizaje Autónomo 1:** diseño del sistema con funciones y paquetes.
- **Aprendizaje Autónomo 2 (esta versión):** el sistema programado con structs, métodos, constructores, slices y maps, encapsulación, manejo de errores e interfaces.

## Cómo ejecutarlo

Requiere Go instalado.

```
go build ./...
go vet ./...
go test ./...
go run ./cmd/biblioteca
```

## Qué hace

El programa muestra un menú en la consola:

| Opción | Qué hace |
|---|---|
| 1 | Registrar un libro o un audiolibro |
| 2 | Mostrar todos los libros |
| 3 | Buscar un libro por título |
| 4 | Cambiar el estado de lectura (Pendiente, Leyendo, Terminado) |
| 5 | Consultar los libros que están en un estado |
| 6 | Mostrar cuántos libros hay en cada estado (Pendiente, Leyendo y Terminado) |
| 7 | Eliminar un libro |
| 8 | Salir |

Los datos viven en memoria mientras el programa está abierto. No hay base de datos, cuentas de usuario ni Internet (se dejó fuera a propósito).

## Estructura

```
mi-biblioteca-personal/
├── go.mod
├── README.md
├── cmd/biblioteca/main.go           # package main: solo arranca el programa
└── internal/
    ├── catalogo/
    │   ├── contenido.go             # interfaz Contenido
    │   ├── obra.go                  # struct Obra (parte común) y sus métodos
    │   ├── libros.go                # struct Libro
    │   ├── audiolibros.go           # struct Audiolibro
    │   ├── biblioteca.go            # struct Biblioteca (la colección)
    │   ├── errores.go               # errores del catálogo
    │   └── catalogo_test.go         # pruebas
    ├── lectura/
    │   ├── estados.go               # tipo Estado y sus métodos
    │   └── estados_test.go          # pruebas
    └── menu/
        └── menu.go                  # menú interactivo en consola
```

Un solo módulo de Go (`go.mod`) y un paquete por cada módulo del sistema, igual que en el Aprendizaje Autónomo 1. No se usan paquetes de terceros, solo la biblioteca estándar de Go.

## Entidades

| Entidad | Paquete | Campos (no exportados) | Constructor | Para qué sirve |
|---|---|---|---|---|
| `Estado` | lectura | es un `string`: Pendiente, Leyendo o Terminado | `ParseEstado(texto)` | El estado de lectura de un libro. |
| `Obra` | catalogo | `titulo`, `autor`, `estado` | `newObra(titulo, autor)` (interno) | Lo que tienen en común todos los libros. |
| `Libro` | catalogo | `Obra` (incrustada), `paginas` | `NewLibro(titulo, autor, paginas)` | Un libro con número de páginas. |
| `Audiolibro` | catalogo | `Obra` (incrustada), `minutos` | `NewAudiolibro(titulo, autor, minutos)` | Un libro que se escucha, con duración. |
| `Biblioteca` | catalogo | `contenidos []Contenido` | `NewBiblioteca()` | La colección que guarda todos los libros. |

## Decisiones de diseño

### 1. Por qué estas entidades

En el Aprendizaje Autónomo 1 guardaba cada libro en **tres listas sueltas** (`titulos`, `autores` y `estados`) y tenía que cuidar que la misma posición fuera el mismo libro. Si me equivocaba al borrar una de las tres, los datos se mezclaban. Un struct agrupa los datos de un libro en un solo valor, y el problema desaparece.

- **`Libro` y `Audiolibro`:** los dos son "algo que se lee o se escucha" y comparten título, autor y estado, pero cada uno tiene un dato propio (páginas o minutos). Por eso son dos entidades.
- **`Obra`:** es la parte común. La incrusté en `Libro` y en `Audiolibro` para no repetir los tres campos ni sus métodos.
- **`Estado`:** lo convertí en un tipo propio para que el compilador no deje mezclar un estado con cualquier otro texto, y para que `Pendiente`, `Leyendo` y `Terminado` sean constantes y no textos escritos a mano en varios lugares.
- **`Biblioteca`:** es la colección. Antes las tres listas vivían dentro del menú; ahora el menú solo la usa.

### 2. Receptor de valor o de puntero

Regla que seguí: **si el método solo lee, receptor de valor; si modifica, receptor de puntero.**

| Método | Receptor | Por qué |
|---|---|---|
| `Titulo()`, `Autor()`, `Estado()`, `Paginas()`, `Minutos()` | valor | Solo leen. Los structs son pequeños y copiarlos es barato. |
| `Tipo()`, `Descripcion()` | valor | Solo arman un texto con los datos. |
| `SetTitulo()`, `SetAutor()`, `SetEstado()`, `SetPaginas()`, `SetMinutos()` | puntero | Modifican el libro. Con receptor de valor cambiarían una copia y el cambio se perdería. |
| `EsValido()`, `String()` (de `Estado`) | valor | `Estado` es un texto y los métodos solo lo leen. |
| Todos los de `Biblioteca` | puntero | Ver abajo. |

**Biblioteca usa puntero incluso en los métodos que solo leen.** Contiene un slice y, si se copiara por valor, un `Agregar` sobre la copia no se vería en la original. Con puntero siempre hay una sola biblioteca. Además, `NewBiblioteca()` devuelve un `*Biblioteca`.

**Los constructores devuelven puntero** (`*Libro`, `*Audiolibro`) porque los setters tienen receptor de puntero y la biblioteca debe guardar el mismo libro, no copias. Por eso solo `*Libro` cumple la interfaz `Contenido` (los métodos con receptor de puntero no son parte del conjunto de métodos del valor).

Ejemplo del código (`obra.go`):

```go
// Receptor de valor: solo lee.
func (o Obra) Titulo() string { return o.titulo }

// Receptor de puntero: modifica la Obra original.
func (o *Obra) SetTitulo(titulo string) error { ... }
```

### 3. Slice o map

- **Slice para guardar los libros** (`contenidos []Contenido`): el orden importa, porque los libros se muestran en el orden en que se registraron.
- **Map para el resumen por estado** (`Resumen() map[lectura.Estado]int`): ahí sí se consulta por clave, `resumen[lectura.Leyendo]`. Se calcula cada vez a partir del slice, así nunca queda desactualizado.
- **Slice para `lectura.Todos()`:** devuelve los tres estados en orden. Como un map no garantiza el orden, recorro este slice para que el resumen siempre salga Pendiente, Leyendo, Terminado.
- **Por qué no usé un map por título** para buscar rápido: si cambiara un título con `SetTitulo`, el map quedaría desactualizado y tendría que mantener dos estructuras iguales, que es justo el problema de las tres listas. Para una biblioteca personal, recorrer el slice para buscar es suficiente.

### 4. Encapsulación

Todos los campos empiezan con minúscula (`titulo`, `autor`, `estado`, `paginas`, `minutos`, `contenidos`), así que **desde otros paquetes no se pueden cambiar directamente**. Se accede con métodos al estilo de Go: `Titulo()` para leer y `SetTitulo()` para modificar (sin la palabra `Get`).

Los **setters tienen receptor de puntero y validan antes de modificar**: si el dato no es válido, devuelven un error y el valor **no cambia**. Ejemplo:

```go
func (o *Obra) SetTitulo(titulo string) error {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return fmt.Errorf("%w: el título es obligatorio", ErrDatosInvalidos)
	}
	o.titulo = titulo
	return nil
}
```

Los constructores reutilizan los setters, así que la validación está en un solo lugar: si cambia una regla, se cambia una vez y vale para el constructor y para el setter.

### 5. Manejo de errores

- **Toda función que puede fallar devuelve `error`**, y quien la llama lo revisa: `NewLibro`, `Agregar`, `Buscar`, `Eliminar`, `PorEstado`, `ContarPorEstado`, `ParseEstado` y todos los setters.
- **Errores con nombre** (`ErrDatosInvalidos`, `ErrDuplicado`, `ErrNoEncontrado`, `ErrEstadoInvalido`): se pueden comprobar con `errors.Is` en lugar de comparar textos.
- **Se envuelven con `%w`** para agregar detalle sin perder el error original. Por ejemplo, `ErrNoEncontrado: "Don Quijote"`.
- **El menú decide qué mostrar.** Con `errors.Is(err, catalogo.ErrNoEncontrado)` muestra "No se encontró el libro."; los demás errores se imprimen tal cual. Ningún error se ignora.
- **Los datos inválidos nunca entran.** Un libro con título vacío, 0 páginas o un título repetido no llega a la biblioteca.

### 6. Interfaz `Contenido`

```go
type Contenido interface {
	Titulo() string
	Autor() string
	Estado() lectura.Estado
	SetEstado(nuevo lectura.Estado) error
	Tipo() string
	Descripcion() string
}
```

- **Dos implementaciones:** `*Libro` y `*Audiolibro`. Se diferencian en `Tipo()` y en `Descripcion()`:
  - `Libro: Don Quijote - Cervantes - Pendiente (863 páginas)`
  - `Audiolibro: Sapiens - Harari - Pendiente (15 h 00 min)`
- **Uso polimórfico:** `Biblioteca` guarda un solo slice `[]Contenido` con los dos tipos mezclados. `Listar()` llama a `Descripcion()` de cada uno sin preguntar si es libro o audiolibro, y el menú llama a `SetEstado()` igual para los dos.
- **La interfaz es pequeña:** solo tiene lo que la biblioteca y el menú necesitan. No incluye `SetTitulo` ni `SetAutor`.
- **Comprobación del compilador:** en `contenido.go`, `var _ Contenido = (*Libro)(nil)` hace que el proyecto no compile si una implementación deja de cumplir la interfaz.

### 7. Dependencias entre paquetes

```
main → menu → catalogo → lectura
          └──────────────→ lectura
```

`main` usa a `menu`; `menu` usa a `catalogo` y a `lectura`; y `catalogo` usa a `lectura`. Las flechas van en un solo sentido, así que no hay importaciones circulares. `lectura` no importa a nadie, y `catalogo` importa a `lectura` porque cada libro tiene un `Estado`. En el Aprendizaje Autónomo 1 ambos paquetes eran independientes; ahora `catalogo` usa el tipo `Estado`, que es lo natural porque el estado es parte del libro.

## De funciones sueltas a métodos

Todas las funciones del Aprendizaje Autónomo 1 pasaron a ser métodos:

| Aprendizaje Autónomo 1 (función) | Aprendizaje Autónomo 2 (método) |
|---|---|
| `catalogo.AgregarLibro(...)` | `NewLibro(...)` / `NewAudiolibro(...)` + `Biblioteca.Agregar(c)` |
| `catalogo.ListarLibros(...)` | `Biblioteca.Listar()` |
| `catalogo.BuscarLibro(...)` | `Biblioteca.Buscar(titulo)` |
| `catalogo.EliminarLibro(...)` | `Biblioteca.Eliminar(titulo)` |
| `lectura.ValidarEstado(...)` | `Estado.EsValido()` y `lectura.ParseEstado(texto)` |
| `lectura.ActualizarEstado(...)` | `Contenido.SetEstado(nuevo)` (`Obra.SetEstado`) |
| `lectura.ConsultarPorEstado(...)` | `Biblioteca.PorEstado(estado)` |
| `lectura.ContarPorEstado(...)` | `Biblioteca.ContarPorEstado(estado)` y `Biblioteca.Resumen()` (la opción 6 del menú usa `Resumen()` para mostrar los tres estados a la vez) |
| `menu.Iniciar()` | `menu.Iniciar()` (igual, pero ahora más corto y con una función por opción) |

Lo que cambió con respecto al diseño del Aprendizaje Autónomo 1:
- Ya no se pasan tres listas ni punteros a listas (`*[]string`) de una función a otra.
- `Buscar` ya no devuelve un índice (o `-1`): devuelve el libro y un error.
- La validación de estados la hacen los métodos; antes la hacía el menú.
- Se agregó el `Audiolibro` y la pregunta del tipo al registrar.

## Pruebas

```
go test ./...
```

Las pruebas comprueban los constructores, que los setters rechacen datos inválidos sin cambiar el valor, el polimorfismo con libros y audiolibros mezclados, y el recorrido completo de la biblioteca: agregar, duplicado, buscar, cambiar estado, consultar, contar y eliminar.

## Comentarios y documentación

- Todo lo exportado (tipos, funciones, métodos, errores y constantes) tiene un comentario de documentación; los de funciones y tipos empiezan con su nombre (se puede ver con `go doc ./internal/catalogo`).
- Las partes con decisiones o difíciles de entender llevan un comentario que explica el **porqué**: el tipo de receptor, por qué la `Biblioteca` usa un slice, por qué un constructor devuelve `nil` explícito, y para qué sirve la comprobación `var _ Contenido = ...`.

## Autora

Luciana Calva