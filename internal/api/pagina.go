package api

import (
	_ "embed"
	"net/http"
)

// paginaHTML es la página de inicio (web/index.html). La directiva go:embed mete el
// archivo dentro del programa al compilarlo, así que el servidor no depende de que
// la carpeta web/ esté presente al ejecutarlo.
//
//go:embed web/index.html
var paginaHTML []byte

// pagina atiende GET /: muestra una página para usar la biblioteca desde el navegador.
// La página no tiene lógica propia: usa los mismos servicios JSON de arriba con fetch.
func (s *Servidor) pagina(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(paginaHTML)
}
