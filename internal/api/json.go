package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"mi-biblioteca-personal/internal/catalogo"
	"mi-biblioteca-personal/internal/lectura"
)

// maxCuerpo es el tamaño máximo del JSON que se acepta (1 MB). Evita que alguien
// mande un cuerpo gigante para gastar la memoria del servidor.
const maxCuerpo = 1 << 20

// contenidoJSON es cómo se ve un libro o audiolibro en el JSON de respuesta.
// Los campos de Libro y Obra no son exportados (encapsulamiento), y encoding/json
// ignora los campos no exportados. Por eso no convierto el struct del catálogo
// directamente: armo este struct aparte, con etiquetas json:"..." que fijan los nombres.
// Así la forma del JSON queda separada de la estructura interna y puedo cambiar una
// sin romper la otra.
type contenidoJSON struct {
	Tipo        string `json:"tipo"`
	Titulo      string `json:"titulo"`
	Autor       string `json:"autor"`
	Estado      string `json:"estado"`
	Paginas     int    `json:"paginas,omitempty"` // solo aparece en libros
	Minutos     int    `json:"minutos,omitempty"` // solo aparece en audiolibros
	Descripcion string `json:"descripcion"`
}

// aJSON convierte una Ficha del catálogo en el formato de respuesta.
func aJSON(f catalogo.Ficha) contenidoJSON {
	return contenidoJSON{
		Tipo:        f.Tipo,
		Titulo:      f.Titulo,
		Autor:       f.Autor,
		Estado:      string(f.Estado),
		Paginas:     f.Paginas,
		Minutos:     f.Minutos,
		Descripcion: f.Descripcion,
	}
}

// aListaJSON convierte varias fichas. Siempre devuelve una lista (nunca nil),
// para que el JSON sea [] y no null cuando no hay resultados.
func aListaJSON(fichas []catalogo.Ficha) []contenidoJSON {
	lista := make([]contenidoJSON, 0, len(fichas))
	for _, f := range fichas {
		lista = append(lista, aJSON(f))
	}
	return lista
}

// solicitudCrear es el JSON que se manda en POST /contenidos.
type solicitudCrear struct {
	Tipo    string `json:"tipo"` // "libro" o "audiolibro"
	Titulo  string `json:"titulo"`
	Autor   string `json:"autor"`
	Paginas int    `json:"paginas"`
	Minutos int    `json:"minutos"`
}

// solicitudEstado es el JSON que se manda en PUT /contenidos/{titulo}/estado.
type solicitudEstado struct {
	Estado string `json:"estado"`
}

// solicitudEditar es el JSON de PATCH /contenidos/{titulo}.
// Uso punteros (*string, *int) para distinguir "no lo mandaron" (nil) de
// "lo mandaron vacío o en 0". Solo se cambia lo que viene en el JSON.
type solicitudEditar struct {
	Autor   *string `json:"autor"`
	Paginas *int    `json:"paginas"`
	Minutos *int    `json:"minutos"`
}

// respuestaError es el JSON que se devuelve cuando algo sale mal.
type respuestaError struct {
	Error string `json:"error"`
}

// respuestaMensaje es el JSON de confirmación (por ejemplo, al eliminar).
type respuestaMensaje struct {
	Mensaje string `json:"mensaje"`
}

// escribirJSON escribe la respuesta con el código HTTP y el encabezado Content-Type.
// El encabezado y el código se escriben ANTES del cuerpo: después ya no se pueden cambiar.
func escribirJSON(w http.ResponseWriter, codigo int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	// Si falla la escritura (por ejemplo, el cliente se desconectó) ya no hay
	// a quién avisar, así que se ignora el error a propósito.
	_ = json.NewEncoder(w).Encode(valor)
}

// leerJSON lee el cuerpo de la solicitud y lo convierte en destino.
// Rechaza campos que no existen en el struct (DisallowUnknownFields): si el cliente
// escribe "titulos" en vez de "titulo", prefiero avisarle que ignorarlo en silencio.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxCuerpo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("%w: el JSON enviado no es válido (%v)", catalogo.ErrDatosInvalidos, err)
	}
	return nil
}

// escribirError convierte un error del catálogo en el código HTTP que le corresponde.
// Aquí se ve para qué sirve errors.Is: los errores llegan envueltos con detalle
// (%w y el título), así que no se pueden comparar con ==; errors.Is mira "adentro"
// del error para saber de qué tipo es, y según eso elijo el código:
//
//	ErrNoEncontrado     -> 404 (no existe)
//	ErrDuplicado        -> 409 (conflicto: ya existe)
//	ErrDatosInvalidos / ErrEstadoInvalido -> 400 (la solicitud está mal hecha)
//	cualquier otro      -> 500 (error mío, no del cliente)
func escribirError(w http.ResponseWriter, err error) {
	codigo := http.StatusInternalServerError
	switch {
	case errors.Is(err, catalogo.ErrNoEncontrado):
		codigo = http.StatusNotFound
	case errors.Is(err, catalogo.ErrDuplicado):
		codigo = http.StatusConflict
	case errors.Is(err, catalogo.ErrDatosInvalidos), errors.Is(err, lectura.ErrEstadoInvalido):
		codigo = http.StatusBadRequest
	}
	escribirJSON(w, codigo, respuestaError{Error: err.Error()})
}
