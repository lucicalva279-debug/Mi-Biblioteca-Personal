// package main del servidor web. Es un programa aparte del menú de consola
// (cmd/biblioteca): los dos usan el mismo paquete catalogo, pero se ejecutan por separado.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"mi-biblioteca-personal/internal/api"
	"mi-biblioteca-personal/internal/catalogo"
)

func main() {
	// El puerto se puede cambiar al ejecutar: go run ./cmd/servidor -addr :9090
	direccion := flag.String("addr", ":8080", "dirección y puerto donde escucha el servidor")
	flag.Parse()

	biblioteca := catalogo.NewBiblioteca()
	servidor := api.NewServidor(biblioteca)

	// Uso http.Server en vez de http.ListenAndServe a secas para poner tiempos
	// límite: si un cliente se queda conectado sin enviar nada, el servidor lo corta.
	srv := &http.Server{
		Addr:              *direccion,
		Handler:           servidor.Rutas(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	log.Printf("Servidor escuchando en http://localhost%s", *direccion)
	log.Fatal(srv.ListenAndServe())
}
