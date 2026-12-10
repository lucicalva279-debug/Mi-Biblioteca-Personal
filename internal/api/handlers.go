package api

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"mi-biblioteca-personal/internal/catalogo"
	"mi-biblioteca-personal/internal/lectura"
)

// listar atiende GET /contenidos: devuelve todos los libros y audiolibros.
func (s *Servidor) listar(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, aListaJSON(s.biblioteca.Fichas()))
}

// crear atiende POST /contenidos: registra un libro o un audiolibro.
// Usa los constructores NewLibro y NewAudiolibro, así que los datos se validan
// igual que en el menú. Responde 201 (creado) y el encabezado Location con la dirección del nuevo.
func (s *Servidor) crear(w http.ResponseWriter, r *http.Request) {
	var sol solicitudCrear
	if err := leerJSON(w, r, &sol); err != nil {
		escribirError(w, err)
		return
	}

	// Se declara como la INTERFAZ Contenido: el switch asigna un *Libro o un
	// *Audiolibro y Agregar los trata igual (polimorfismo).
	var nuevo catalogo.Contenido
	switch strings.ToLower(strings.TrimSpace(sol.Tipo)) {
	case "libro":
		l, err := catalogo.NewLibro(sol.Titulo, sol.Autor, sol.Paginas)
		if err != nil {
			escribirError(w, err)
			return // importante: no asignar l a nuevo, sería una interfaz "nil con tipo" que no es nil
		}
		nuevo = l
	case "audiolibro":
		a, err := catalogo.NewAudiolibro(sol.Titulo, sol.Autor, sol.Minutos)
		if err != nil {
			escribirError(w, err)
			return
		}
		nuevo = a
	default:
		escribirError(w, fmt.Errorf("%w: el tipo debe ser \"libro\" o \"audiolibro\"", catalogo.ErrDatosInvalidos))
		return
	}

	// La ficha se arma ANTES de agregar: el contenido todavía es solo mío. Después de
	// Agregar otra solicitud podría modificarlo o eliminarlo, y yo estaría leyendo a medias.
	ficha := catalogo.NuevaFicha(nuevo)
	if err := s.biblioteca.Agregar(nuevo); err != nil {
		escribirError(w, err)
		return
	}
	w.Header().Set("Location", "/contenidos/"+url.PathEscape(ficha.Titulo))
	escribirJSON(w, http.StatusCreated, aJSON(ficha))
}

// obtener atiende GET /contenidos/{titulo}: devuelve uno solo, o 404 si no existe.
// r.PathValue("titulo") ya viene decodificado: "El%20Quijote" llega como "El Quijote".
func (s *Servidor) obtener(w http.ResponseWriter, r *http.Request) {
	ficha, err := s.biblioteca.FichaDe(r.PathValue("titulo"))
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aJSON(ficha))
}

// editar atiende PATCH /contenidos/{titulo}: corrige autor, páginas o minutos.
// Es el servicio que usa los SETTERS (SetAutor, SetPaginas, SetMinutos): el JSON nunca
// toca los campos directamente, todo pasa por los métodos que validan.
// Solo cambia lo que venga en el JSON.
func (s *Servidor) editar(w http.ResponseWriter, r *http.Request) {
	var sol solicitudEditar
	if err := leerJSON(w, r, &sol); err != nil {
		escribirError(w, err)
		return
	}
	if sol.Autor == nil && sol.Paginas == nil && sol.Minutos == nil {
		escribirError(w, fmt.Errorf("%w: no se envió ningún dato para cambiar", catalogo.ErrDatosInvalidos))
		return
	}

	ficha, err := s.biblioteca.Editar(r.PathValue("titulo"), func(c catalogo.Contenido) error {
		// Primero reviso todo y después cambio, para que no quede a medias:
		// si el autor es inválido no se debe cambiar tampoco la cantidad de páginas.
		if sol.Autor != nil && strings.TrimSpace(*sol.Autor) == "" {
			return fmt.Errorf("%w: el autor es obligatorio", catalogo.ErrDatosInvalidos)
		}
		switch v := c.(type) {
		case *catalogo.Libro:
			if sol.Minutos != nil {
				return fmt.Errorf("%w: un libro no tiene minutos, use paginas", catalogo.ErrDatosInvalidos)
			}
			if sol.Paginas != nil {
				if err := v.SetPaginas(*sol.Paginas); err != nil {
					return err
				}
			}
		case *catalogo.Audiolibro:
			if sol.Paginas != nil {
				return fmt.Errorf("%w: un audiolibro no tiene páginas, use minutos", catalogo.ErrDatosInvalidos)
			}
			if sol.Minutos != nil {
				if err := v.SetMinutos(*sol.Minutos); err != nil {
					return err
				}
			}
		}
		if sol.Autor != nil {
			return c.SetAutor(*sol.Autor)
		}
		return nil
	})
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aJSON(ficha))
}

// cambiarEstado atiende PUT /contenidos/{titulo}/estado con {"estado": "Leyendo"}.
// Usa lectura.ParseEstado: acepta "leyendo", "LEYENDO " o "Leyendo" y lo convierte
// al tipo Estado; si no existe, devuelve ErrEstadoInvalido (400).
func (s *Servidor) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	var sol solicitudEstado
	if err := leerJSON(w, r, &sol); err != nil {
		escribirError(w, err)
		return
	}
	estado, err := lectura.ParseEstado(sol.Estado)
	if err != nil {
		escribirError(w, err)
		return
	}
	ficha, err := s.biblioteca.CambiarEstado(r.PathValue("titulo"), estado)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aJSON(ficha))
}

// eliminar atiende DELETE /contenidos/{titulo}.
func (s *Servidor) eliminar(w http.ResponseWriter, r *http.Request) {
	titulo := r.PathValue("titulo")
	if err := s.biblioteca.Eliminar(titulo); err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, respuestaMensaje{Mensaje: fmt.Sprintf("se eliminó %q", titulo)})
}

// estados atiende GET /estados: devuelve los estados de lectura válidos.
// Sirve para que quien use la API sepa qué valores puede mandar en PUT .../estado.
func (s *Servidor) estados(w http.ResponseWriter, r *http.Request) {
	lista := make([]string, 0, 3)
	for _, e := range lectura.Todos() {
		lista = append(lista, string(e))
	}
	escribirJSON(w, http.StatusOK, map[string][]string{"estados": lista})
}

// porEstado atiende GET /estados/{estado}/contenidos: lo que hay en ese estado.
func (s *Servidor) porEstado(w http.ResponseWriter, r *http.Request) {
	estado, err := lectura.ParseEstado(r.PathValue("estado"))
	if err != nil {
		escribirError(w, err)
		return
	}
	fichas, err := s.biblioteca.FichasPorEstado(estado)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, aListaJSON(fichas))
}

// resumen atiende GET /resumen: total y cuántos hay en cada estado.
func (s *Servidor) resumen(w http.ResponseWriter, r *http.Request) {
	porEstado := make(map[string]int)
	for estado, cantidad := range s.biblioteca.Resumen() {
		porEstado[string(estado)] = cantidad
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"total":      s.biblioteca.Total(),
		"por_estado": porEstado,
	})
}
