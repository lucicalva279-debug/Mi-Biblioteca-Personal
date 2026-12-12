// Package api expone la biblioteca como servicios web que reciben y responden JSON.
//
// Es una capa delgada: no tiene reglas de negocio. Cada servicio (handler) hace
// tres cosas: lee la solicitud, llama a un método de catalogo y escribe la respuesta.
// Todas las reglas (validar, evitar duplicados, proteger con candado) siguen en
// catalogo, así el menú de consola y la API web usan exactamente la misma lógica.
package api

import (
	"net/http"

	"mi-biblioteca-personal/internal/catalogo"
)

// Servidor guarda la biblioteca que atienden los servicios.
// Todas las solicitudes comparten la MISMA biblioteca (por eso es un puntero);
// la protección contra la concurrencia está dentro de Biblioteca.
type Servidor struct {
	biblioteca *catalogo.Biblioteca
}

// NewServidor crea el servidor para una biblioteca ya creada.
// Recibe la biblioteca desde afuera (en vez de crearla aquí) para que las pruebas
// puedan darle una biblioteca limpia cada vez.
func NewServidor(b *catalogo.Biblioteca) *Servidor {
	return &Servidor{biblioteca: b}
}

// Rutas arma la tabla de servicios: qué método HTTP y qué dirección atiende cada handler.
// Los patrones con método ("GET /contenidos") y con {variables} requieren Go 1.22 o superior.
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()
	// La página de inicio. "{$}" significa "exactamente /": sin eso, GET / atendería cualquier dirección.
	mux.HandleFunc("GET /{$}", s.pagina)
	mux.HandleFunc("GET /contenidos", s.listar)                        // 1. listar todo
	mux.HandleFunc("POST /contenidos", s.crear)                        // 2. registrar libro o audiolibro
	mux.HandleFunc("GET /contenidos/{titulo}", s.obtener)              // 3. consultar uno
	mux.HandleFunc("PATCH /contenidos/{titulo}", s.editar)             // 4. corregir autor, páginas o minutos
	mux.HandleFunc("PUT /contenidos/{titulo}/estado", s.cambiarEstado) // 5. cambiar estado de lectura
	mux.HandleFunc("DELETE /contenidos/{titulo}", s.eliminar)          // 6. eliminar
	mux.HandleFunc("GET /estados", s.estados)                          // 7. estados válidos
	mux.HandleFunc("GET /estados/{estado}/contenidos", s.porEstado)    // 8. filtrar por estado
	mux.HandleFunc("GET /resumen", s.resumen)                          // 9. cuántos hay en cada estado
	return mux
}
