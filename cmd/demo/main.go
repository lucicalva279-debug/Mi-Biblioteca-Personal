// package main de la demostración: un cliente que llama a los servicios del
// servidor, uno por uno, y muestra qué envía y qué recibe. Sirve para probar el
// sistema (y para grabar el video) sin escribir comandos largos a mano.
//
// Primero se arranca el servidor (go run ./cmd/servidor) y en otra terminal:
//
//	go run ./cmd/demo
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

var (
	base     = flag.String("url", "http://localhost:8080", "dirección del servidor")
	sinPausa = flag.Bool("sin-pausas", false, "no esperar Enter entre pasos")
	lector   = bufio.NewReader(os.Stdin)
)

// llamar envía una solicitud, muestra lo enviado y lo recibido, y devuelve el código HTTP.
func llamar(titulo, metodo, ruta, cuerpo string) int {
	fmt.Printf("\n=== %s\n", titulo)
	fmt.Printf("--> %s %s\n", metodo, ruta)
	if cuerpo != "" {
		fmt.Printf("    JSON enviado: %s\n", cuerpo)
	}
	codigo, respuesta, err := enviar(metodo, ruta, cuerpo)
	if err != nil {
		fmt.Println("    ERROR de conexión (¿está el servidor andando?):", err)
		os.Exit(1)
	}
	fmt.Printf("<-- %d %s\n", codigo, http.StatusText(codigo))
	fmt.Println(bonito(respuesta))
	pausa()
	return codigo
}

// enviar hace la solicitud HTTP y devuelve código y cuerpo, sin imprimir nada.
func enviar(metodo, ruta, cuerpo string) (int, []byte, error) {
	req, err := http.NewRequest(metodo, *base+ruta, bytes.NewBufferString(cuerpo))
	if err != nil {
		return 0, nil, err
	}
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	datos, err := io.ReadAll(resp.Body)
	return resp.StatusCode, datos, err
}

// bonito reacomoda el JSON con sangría para que se lea bien en pantalla.
func bonito(datos []byte) string {
	var sal bytes.Buffer
	if err := json.Indent(&sal, datos, "    ", "  "); err != nil {
		return string(datos)
	}
	return "    " + sal.String()
}

func pausa() {
	if *sinPausa {
		return
	}
	fmt.Print("\n(Enter para continuar) ")
	_, _ = lector.ReadString('\n')
}

func main() {
	flag.Parse()
	dracula := "/contenidos/" + url.PathEscape("Drácula")
	doctorSueno := "/contenidos/" + url.PathEscape("Doctor Sueño")

	fmt.Println("PARTE A: los 9 servicios, uno por uno")
	fmt.Println("(Antes de empezar conviene reiniciar el servidor para que la biblioteca esté vacía.)")

	llamar("1. Listar (al inicio está vacía)", "GET", "/contenidos", "")
	llamar("2. Registrar un libro", "POST", "/contenidos",
		`{"tipo":"libro","titulo":"Drácula","autor":"Bram Stoker","paginas":418}`)
	llamar("2. Registrar un audiolibro", "POST", "/contenidos",
		`{"tipo":"audiolibro","titulo":"Doctor Sueño","autor":"Stephen King","minutos":1236}`)
	llamar("3. Consultar uno por título", "GET", dracula, "")
	llamar("4. Corregir el autor (usa SetAutor)", "PATCH", dracula, `{"autor":"Abraham Stoker"}`)
	llamar("5. Cambiar el estado a Leyendo", "PUT", dracula+"/estado", `{"estado":"leyendo"}`)
	llamar("7. Ver qué estados existen", "GET", "/estados", "")
	llamar("8. Filtrar: lo que estoy leyendo", "GET", "/estados/Leyendo/contenidos", "")
	llamar("9. Resumen por estado", "GET", "/resumen", "")
	llamar("6. Eliminar el audiolibro", "DELETE", doctorSueno, "")

	fmt.Println("\nCasos de error: cada error del catálogo se convierte en su código HTTP")
	llamar("Título repetido -> 409", "POST", "/contenidos",
		`{"tipo":"libro","titulo":"Drácula","autor":"X","paginas":10}`)
	llamar("Páginas en 0 -> 400", "POST", "/contenidos",
		`{"tipo":"libro","titulo":"Otro","autor":"X","paginas":0}`)
	llamar("Estado que no existe -> 400", "PUT", dracula+"/estado", `{"estado":"Abandonado"}`)
	llamar("Libro que no existe -> 404", "GET", "/contenidos/Nada", "")

	concurrencia()
}

// concurrencia manda muchas solicitudes al mismo tiempo, cada una en su goroutine.
func concurrencia() {
	fmt.Println("\n\nPARTE B: concurrencia (varias solicitudes a la vez)")
	pausa()

	// 1. 100 libros distintos al mismo tiempo: deben quedar los 100.
	fmt.Println("\n=== 100 libros registrados al mismo tiempo")
	_, antes, _ := enviar("GET", "/resumen", "")
	fmt.Println("Antes:", string(bytes.TrimSpace(antes)))
	contar := contador()
	inicio := time.Now()
	var wg sync.WaitGroup
	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cuerpo := fmt.Sprintf(`{"tipo":"libro","titulo":"Concurrente %d","autor":"Demo","paginas":%d}`, i, i)
			codigo, _, _ := enviar("POST", "/contenidos", cuerpo)
			contar.sumar(codigo)
		}(i)
	}
	wg.Wait()
	fmt.Printf("100 solicitudes en %v. Códigos recibidos: %s\n", time.Since(inicio).Round(time.Millisecond), contar)
	_, despues, _ := enviar("GET", "/resumen", "")
	fmt.Println("Después:", string(bytes.TrimSpace(despues)), "(deben ser 100 más que antes)")
	pausa()

	// 2. El mismo título 30 veces a la vez: solo una debe crearse.
	fmt.Println("\n=== 30 solicitudes a la vez con el MISMO título")
	contar = contador()
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codigo, _, _ := enviar("POST", "/contenidos",
				`{"tipo":"libro","titulo":"Solo Uno","autor":"Demo","paginas":5}`)
			contar.sumar(codigo)
		}()
	}
	wg.Wait()
	fmt.Printf("Códigos recibidos: %s (debe haber un solo 201 y 29 con 409)\n", contar)
	pausa()

	// 3. Lecturas y cambios mezclados sobre el mismo libro.
	fmt.Println("\n=== 200 solicitudes mezcladas (leer y cambiar el estado a la vez)")
	contar = contador()
	estados := []string{"Pendiente", "Leyendo", "Terminado"}
	ruta := "/contenidos/" + url.PathEscape("Solo Uno")
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var codigo int
			if i%2 == 0 {
				codigo, _, _ = enviar("GET", ruta, "")
			} else {
				codigo, _, _ = enviar("PUT", ruta+"/estado", fmt.Sprintf(`{"estado":%q}`, estados[i%3]))
			}
			contar.sumar(codigo)
		}(i)
	}
	wg.Wait()
	fmt.Printf("Códigos recibidos: %s (todos deben ser 200)\n", contar)
}

// conteo cuenta cuántas veces salió cada código HTTP. Tiene su propio candado porque
// las goroutines de arriba lo usan al mismo tiempo (el mismo problema que resuelve Biblioteca).
type conteo struct {
	mu      sync.Mutex
	codigos map[int]int
}

func contador() *conteo { return &conteo{codigos: map[int]int{}} }

func (c *conteo) sumar(codigo int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.codigos[codigo]++
}

func (c *conteo) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	texto := ""
	for codigo, n := range c.codigos {
		texto += fmt.Sprintf("%d x%d  ", codigo, n)
	}
	return texto
}
