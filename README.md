# Mi Biblioteca Personal

Sistema en Go para llevar el registro de mis libros y audiolibros: título, autor y si está pendiente, lo estoy leyendo o ya lo terminé. Empezó como un programa de consola y en esta última entrega lo expuse también como servicio web que recibe y responde JSON.

Proyecto del curso Programación Orientada a Objetos (Go), UIDE.

| | |
|---|---|
| Autora | Luciana Calva |
| Carrera | Ingeniería en Ciberseguridad |
| Entrega | Evaluación en Contacto con el Docente: Generación de Servicios Web del Sistema |
| Fecha | Diciembre de 2026 |
| Modalidad | Individual |

## Cómo se fue armando

| Entrega | Qué agregué |
|---|---|
| Aprendizaje Autónomo 1 | Diseño con funciones y paquetes. Los libros vivían en tres listas sueltas. |
| Aprendizaje Autónomo 2 | Structs, métodos, constructores, encapsulación, errores e interfaz `Contenido`. |
| Esta entrega | Servicios web con JSON, concurrencia con candado y pruebas de servicios. |

## Objetivo

Que una persona pueda administrar su biblioteca desde la consola o desde cualquier programa que sepa hablar HTTP, usando **la misma lógica** en los dos casos. La consola y la web no se escriben dos veces: las dos usan el paquete `catalogo`.

## Cómo ejecutarlo

Requiere Go 1.22 o superior (las rutas del tipo `GET /contenidos/{titulo}` no existen en versiones anteriores). Se revisa con `go version`.

```
go build ./...
go vet ./...
go test ./...
```

Menú de consola:

```
go run ./cmd/biblioteca
```

Servidor web (queda escuchando en http://localhost:8080):

```
go run ./cmd/servidor
go run ./cmd/servidor -addr :9090      # para usar otro puerto
```

Con el servidor andando, se abre **http://localhost:8080** en el navegador: ahí hay una página para agregar libros y audiolibros, cambiar su estado, corregir el autor y eliminarlos. Cada botón llama a uno de los servicios de abajo.

Demostración de los servicios por terminal (con el servidor andando en otra terminal):

```
go run ./cmd/demo
```

## Servicios web

Todos reciben y responden JSON. Cuando algo sale mal responden `{"error": "..."}` con el código HTTP que corresponde.

| # | Servicio | JSON que recibe | Qué responde | Códigos |
|---|---|---|---|---|
| 1 | `GET /contenidos` | — | Lista de libros y audiolibros | 200 |
| 2 | `POST /contenidos` | `tipo`, `titulo`, `autor` y `paginas` o `minutos` | El contenido creado | 201, 400, 409 |
| 3 | `GET /contenidos/{titulo}` | — | Un contenido | 200, 404 |
| 4 | `PATCH /contenidos/{titulo}` | `autor`, `paginas` o `minutos` (solo lo que se quiere cambiar) | El contenido actualizado | 200, 400, 404 |
| 5 | `PUT /contenidos/{titulo}/estado` | `estado` | El contenido con el estado nuevo | 200, 400, 404 |
| 6 | `DELETE /contenidos/{titulo}` | — | Mensaje de confirmación | 200, 404 |
| 7 | `GET /estados` | — | Estados válidos | 200 |
| 8 | `GET /estados/{estado}/contenidos` | — | Lista de los que están en ese estado | 200, 400 |
| 9 | `GET /resumen` | — | Total y cantidad por estado | 200 |

`GET`, `POST`, `PUT`, `PATCH` y `DELETE` son los métodos HTTP: dicen qué se quiere hacer (consultar, crear, cambiar, cambiar solo una parte y eliminar). Los códigos son los de la web: 200 salió bien, 201 se creó, 400 la solicitud está mal hecha, 404 no existe, 409 ya existe.

Para probarlos desde la terminal hice un programa de demostración, `cmd/demo`, que llama a los 9 servicios en orden, muestra el JSON que envía y la respuesta que recibe, y al final lanza solicitudes simultáneas. Con el servidor andando en una terminal, en otra:

```
go run ./cmd/demo
```

Espera un Enter entre paso y paso (con `-sin-pausas` corre todo seguido).

Respuesta de ejemplo al registrar un libro:

```json
{
  "tipo": "Libro",
  "titulo": "Drácula",
  "autor": "Bram Stoker",
  "estado": "Pendiente",
  "paginas": 418,
  "descripcion": "Libro: Drácula - Bram Stoker - Pendiente (418 páginas)"
}
```

### Por qué elegí estos servicios

El menú de consola tenía 8 opciones: 7 funciones (registrar, mostrar, buscar, cambiar estado, consultar por estado, contar y eliminar) y la 8, que es Salir y no se convierte en servicio. Esas 7 funciones pasaron a ser servicios (1, 2, 3, 5, 6, 8 y 9 de la tabla). Dejé fuera a propósito lo que el sistema no hace: usuarios, préstamos y base de datos. Son la misma funcionalidad que en las entregas anteriores, así la entrega 3 es el mismo sistema con otra forma de usarlo.

Agregué dos que el menú no tenía (4 y 7 de la tabla), y con eso son 7 + 2 = 9:

- **`GET /estados`**: quien use la API necesita saber qué valores acepta `PUT .../estado`.
- **`PATCH /contenidos/{titulo}`**: corrige datos sin borrar y volver a registrar. Es además el servicio que usa los setters (`SetAutor`, `SetPaginas`, `SetMinutos`), así que muestra que el JSON nunca toca los campos directamente.

## Estructura

```
mi-biblioteca-personal/
├── go.mod
├── README.md
├── docs/
│   └── diagrama-clases.png
├── cmd/
│   ├── biblioteca/main.go     # arranca el menú de consola
│   ├── servidor/main.go       # arranca el servidor web
│   └── demo/main.go           # cliente que prueba los servicios y la concurrencia
└── internal/
    ├── catalogo/              # Obra, Libro, Audiolibro, Biblioteca, interfaz Contenido, errores
    ├── lectura/               # tipo Estado
    ├── menu/                  # menú de consola
    └── api/                   # servicios web
        ├── api.go             # tabla de rutas
        ├── pagina.go          # entrega la página de inicio (GET /)
        ├── web/index.html     # página de inicio (formulario y tabla)
        ├── handlers.go        # un método por servicio
        ├── json.go            # formato del JSON y errores -> códigos HTTP
        └── api_test.go        # pruebas de servicios, aceptación y concurrencia
```

## Diagrama de clases

![Diagrama de clases](docs/diagrama-clases.png)

Cómo leerlo: `Libro` y `Audiolibro` incrustan a `Obra` (rombo negro) y cumplen la interfaz `Contenido` (línea punteada con triángulo). `Biblioteca` guarda una lista de `Contenido` (rombo blanco) y la usa `Servidor`. El menú de consola usa esa misma `Biblioteca`; no se dibujó para no llenar el diagrama.

`Ficha` es la copia de datos que la biblioteca le da a la API; la API la convierte en JSON. Los detalles de esa decisión están más abajo.

## Decisiones de diseño

### 1. Un programa para la consola y otro para la web

`cmd/biblioteca` y `cmd/servidor` son dos programas separados que comparten `internal/catalogo`. Podría haber agregado un `-web` al mismo `main`, pero preferí no mezclar un programa que lee del teclado con uno que se queda escuchando conexiones. Así el menú de las entregas anteriores quedó intacto y sigue funcionando.

### 2. La API es una capa fina sobre `catalogo`

El paquete `api` no tiene reglas de negocio. Cada servicio hace tres cosas: lee el JSON, llama a un método de `catalogo` y escribe la respuesta. Validar títulos, evitar duplicados o rechazar estados inválidos sigue pasando en `catalogo`, por eso la consola y la web se comportan igual. Si la validación estuviera en los handlers, tendría que escribirla dos veces y las dos versiones se irían separando.

### 3. El JSON no sale directo de los structs

Los campos de `Libro` y `Obra` empiezan con minúscula (encapsulación), y `encoding/json` ignora los campos no exportados: un `Libro` convertido a JSON saldría como `{}`. Había dos salidas: volver públicos los campos, que rompe la encapsulación de la entrega 2, o armar un struct aparte para la respuesta. Elegí lo segundo (`contenidoJSON`, con etiquetas como `json:"titulo"`). Además, así la forma del JSON queda separada de la estructura interna y puedo cambiar una sin romper la otra. Y `catalogo` no sabe nada de JSON ni de HTTP.

### 4. Concurrencia: un candado dentro de `Biblioteca`

En Go cada solicitud HTTP corre en su propia goroutine, así que varias pueden tocar la misma `Biblioteca` a la vez. Un `append` simultáneo sobre el mismo slice puede perder libros o hacer fallar el programa.

Lo resolví con un `sync.RWMutex`:

- los métodos que **leen** usan `RLock`: muchos pueden leer al mismo tiempo;
- los que **modifican** usan `Lock`: entra uno solo y los demás esperan.

Por qué así:

- **`RWMutex` y no `Mutex`.** En una biblioteca se consulta mucho más de lo que se modifica, y las lecturas no necesitan esperarse entre sí.
- **El candado está dentro de `Biblioteca`, no en la API.** La protección viaja con los datos. Si mañana otro programa usa `Biblioteca`, queda protegido sin acordarse de nada. Si estuviera en la API, bastaría olvidarse en un handler para tener un error.
- **Revisar y modificar con el mismo candado.** En `Agregar`, la comprobación de duplicado y el `append` van juntos. Si el candado se soltara entre las dos cosas, dos solicitudes con el mismo título podrían pasar la revisión a la vez y quedar repetidas. Lo comprueba `TestConcurrenciaDuplicados`: 30 solicitudes iguales a la vez, una sola se crea.
- **Canales no.** Un canal serviría con un diseño donde una sola goroutine es dueña de los datos y las demás le piden cosas. Para un slice compartido que se consulta y se modifica, el candado es más corto y más fácil de explicar.
- **`resumenSinCandado`.** `ContarPorEstado` necesita el resumen. Si llamara a `Resumen()` estando ya dentro de un `RLock`, pediría el candado dos veces; si en medio llega un escritor, las dos goroutines se esperan y el programa se congela. Por eso hay una versión interna que no pide el candado.

### 5. `Ficha`: la API no toca los objetos guardados

Cuando el candado se suelta, otra solicitud puede modificar el libro. Si el handler guardara el `Contenido` y leyera sus datos después, podría leer a medias. Por eso `Biblioteca` entrega **copias** (`Ficha`) armadas dentro del candado. Las operaciones que cambian algo (`CambiarEstado`, `Editar`) también buscan y modifican dentro del mismo candado, así nadie puede eliminar el libro entre el "buscar" y el "cambiar".

`Buscar` (que devuelve el objeto guardado) quedó para el menú de consola, que atiende a una persona a la vez; la API no lo usa.

### 6. Errores de `catalogo` a códigos HTTP

Los errores ya existían (`ErrNoEncontrado`, `ErrDuplicado`, `ErrDatosInvalidos`, `ErrEstadoInvalido`). La API los traduce en un solo lugar, `escribirError`, con `errors.Is`:

| Error | Código |
|---|---|
| `ErrNoEncontrado` | 404 |
| `ErrDuplicado` | 409 |
| `ErrDatosInvalidos`, `ErrEstadoInvalido` | 400 |
| cualquier otro | 500 |

Hace falta `errors.Is` y no `==` porque los errores llegan envueltos con detalle (`fmt.Errorf("%w: %q", ...)`): el mensaje trae el título, así que ya no es idéntico al error base, pero `errors.Is` sigue reconociendo de qué tipo es. El 500 queda para lo que no es culpa de quien llamó.

### 7. `PATCH` con punteros

En `PATCH /contenidos/{titulo}` los campos del JSON son `*string` y `*int`. Con un `int` normal no podría distinguir "no mandaron páginas" de "mandaron 0". Con puntero, `nil` significa que no vino y solo se cambia lo que vino. Antes de cambiar nada se revisa todo, para que una edición inválida no deje cambios a medias (por ejemplo, autor válido y páginas negativas: no se cambia ninguno). Hay una prueba que lo comprueba.

### 8. Otros detalles

- **Constructores en vez de armar el struct en el handler.** `crear` usa `NewLibro` y `NewAudiolibro`, así que los datos de la web pasan por las mismas validaciones que los del menú.
- **`DisallowUnknownFields`.** Si el cliente escribe `"titulos"` en vez de `"titulo"`, prefiero avisarle con un 400 que ignorarlo en silencio.
- **Límite de 1 MB** al cuerpo de la solicitud y tiempos máximos en el servidor, para que un cliente no pueda quedarse conectado sin hacer nada.
- **`ParseEstado`** acepta `leyendo`, `LEYENDO ` o `Leyendo`, porque en una API nadie debería recibir un error por una mayúscula.
- **Listas vacías como `[]`, no `null`.** Es más cómodo para quien consume el JSON.

## Pruebas

```
go test ./...
$env:CGO_ENABLED=1; go test -race ./...
```

| Tipo | Dónde | Qué comprueba |
|---|---|---|
| Unitarias | `catalogo_test.go`, `estados_test.go` | Constructores, setters que rechazan datos inválidos, polimorfismo, operaciones de la biblioteca. |
| Servicios | `api_test.go` (`TestServicios`, `TestErroresHTTP`) | Los 9 servicios con `net/http/httptest`, y 17 casos de error con su código HTTP. |
| Aceptación | `TestEscenarioAceptacion` | Pasos de una persona: registrar, consultar, empezar a leer, ver el resumen, terminar, eliminar y comprobar que ya no está. |
| Concurrencia | `TestConcurrenciaCrear`, `TestConcurrenciaDuplicados`, `TestConcurrenciaMezcla`, `TestBibliotecaConcurrente` | 100 creaciones a la vez, 30 duplicados a la vez, 150 solicitudes mezcladas y la biblioteca usada directamente desde 50 goroutines. |

`go test -race` activa el detector de carreras de Go. Necesita un compilador de C (gcc) instalado y `CGO_ENABLED=1` (en PowerShell: `$env:CGO_ENABLED=1; go test -race ./...`).

Las pruebas están en `internal/api/api_test.go`, `internal/catalogo/catalogo_test.go` y `internal/lectura/estados_test.go`. Para ver el nombre de cada una: `go test -v ./...`.

## Problemas que tuve

- **`go test -race` no funcionaba en mi computadora** (Windows). Salía `-race requires cgo` y después `gcc not found`: el detector de carreras necesita un compilador de C. Instalé GCC (WinLibs) con `winget`, busqué su carpeta (`WinGet\Packages\...`) y la agregué a la variable de entorno `Path` para que la terminal reconociera `gcc`. Después de eso las pruebas de `api`, `catalogo` y `lectura` pasaron con `go test -race ./...` sin ningún `DATA RACE`.
- **Conflicto en el README al subir a GitHub.** Hice `git pull` con cambios en los dos lados y Git dejó marcas de conflicto dentro del archivo, que subí por error. Lo corregí reemplazando el archivo completo por la versión limpia.
- **Tres listas sueltas** (entrega 1): era fácil que quedaran desalineadas. Fue la razón de pasar a structs en la entrega 2.

## Limitaciones

- **Los datos viven en memoria.** Al cerrar el servidor se pierden. No hay base de datos porque no era parte del alcance; lo siguiente sería guardar en archivo o en una base de datos detrás de una interfaz.
- **El título es el identificador.** Los títulos con `/` no se pueden usar en la dirección, y no hay `PATCH` para cambiar el título (obligaría a revisar duplicados).
- **No hay usuarios ni autenticación.** Cualquiera que llegue al puerto puede modificar la biblioteca.
- **El candado protege un solo proceso.** Si hubiera varias copias del servidor, cada una tendría su propia biblioteca.

## Autora

Luciana Calva