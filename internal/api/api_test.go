package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"mi-biblioteca-personal/internal/catalogo"
)

// nuevoServidorDePrueba crea un servidor con una biblioteca vacía.
// Cada prueba pide el suyo, así ninguna depende de lo que dejó otra.
func nuevoServidorDePrueba() *httptest.Server {
	return httptest.NewServer(NewServidor(catalogo.NewBiblioteca()).Rutas())
}

// llamar envía una solicitud y devuelve el código HTTP y el JSON de respuesta como map.
// Si la respuesta es una lista, queda en res["_lista"].
func llamar(t *testing.T, srv *httptest.Server, metodo, ruta, cuerpo string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(metodo, srv.URL+ruta, strings.NewReader(cuerpo))
	if err != nil {
		t.Fatalf("no se pudo armar la solicitud: %v", err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("falló la solicitud %s %s: %v", metodo, ruta, err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("%s %s: Content-Type = %q, se esperaba application/json", metodo, ruta, ct)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	res := map[string]any{}
	if err := json.Unmarshal(buf.Bytes(), &res); err != nil {
		var lista []any
		if err2 := json.Unmarshal(buf.Bytes(), &lista); err2 != nil {
			t.Fatalf("%s %s: la respuesta no es JSON: %q", metodo, ruta, buf.String())
		}
		res["_lista"] = lista
	}
	return resp.StatusCode, res
}

const libroDracula = `{"tipo":"libro","titulo":"Drácula","autor":"Bram Stoker","paginas":418}`
const audioDoctorSueno = `{"tipo":"audiolibro","titulo":"Doctor Sueño","autor":"Stephen King","minutos":1236}`

// TestServicios prueba cada uno de los 9 servicios con un caso que debe funcionar.
func TestServicios(t *testing.T) {
	srv := nuevoServidorDePrueba()
	defer srv.Close()

	pasos := []struct {
		nombre, metodo, ruta, cuerpo string
		esperado                     int
	}{
		{"1 listar (vacío)", "GET", "/contenidos", "", 200},
		{"2 crear libro", "POST", "/contenidos", libroDracula, 201},
		{"2 crear audiolibro", "POST", "/contenidos", audioDoctorSueno, 201},
		{"3 consultar uno (título con espacio)", "GET", "/contenidos/" + url.PathEscape("Drácula"), "", 200},
		{"4 editar páginas y autor", "PATCH", "/contenidos/" + url.PathEscape("Drácula"), `{"autor":"A. Stoker","paginas":450}`, 200},
		{"5 cambiar estado", "PUT", "/contenidos/" + url.PathEscape("Drácula") + "/estado", `{"estado":"leyendo"}`, 200},
		{"7 estados válidos", "GET", "/estados", "", 200},
		{"8 filtrar por estado", "GET", "/estados/Leyendo/contenidos", "", 200},
		{"9 resumen", "GET", "/resumen", "", 200},
		{"6 eliminar", "DELETE", "/contenidos/" + url.PathEscape("Doctor Sueño"), "", 200},
	}
	for _, p := range pasos {
		codigo, res := llamar(t, srv, p.metodo, p.ruta, p.cuerpo)
		if codigo != p.esperado {
			t.Errorf("%s: código %d, se esperaba %d (respuesta: %v)", p.nombre, codigo, p.esperado, res)
		}
	}
}

// TestEscenarioAceptacion sigue los pasos de una persona usando la biblioteca:
// "registro un libro, lo consulto, empiezo a leerlo, corrijo un dato, lo termino y lo elimino".
func TestEscenarioAceptacion(t *testing.T) {
	srv := nuevoServidorDePrueba()
	defer srv.Close()
	ruta := "/contenidos/" + url.PathEscape("Drácula")

	// 1. Registro un libro: queda Pendiente y con sus páginas.
	codigo, res := llamar(t, srv, "POST", "/contenidos", libroDracula)
	if codigo != 201 || res["estado"] != "Pendiente" || res["paginas"] != float64(418) {
		t.Fatalf("crear: código %d, respuesta %v", codigo, res)
	}
	// 2. Lo consulto y veo los mismos datos.
	codigo, res = llamar(t, srv, "GET", ruta, "")
	if codigo != 200 || res["titulo"] != "Drácula" || res["autor"] != "Bram Stoker" {
		t.Fatalf("consultar: código %d, respuesta %v", codigo, res)
	}
	// 3. Empiezo a leerlo (escribo el estado en minúsculas a propósito).
	codigo, res = llamar(t, srv, "PUT", ruta+"/estado", `{"estado":"leyendo"}`)
	if codigo != 200 || res["estado"] != "Leyendo" {
		t.Fatalf("cambiar estado: código %d, respuesta %v", codigo, res)
	}
	// 4. El resumen debe mostrar 1 en Leyendo y 0 en los otros.
	_, res = llamar(t, srv, "GET", "/resumen", "")
	por, _ := res["por_estado"].(map[string]any)
	if res["total"] != float64(1) || por["Leyendo"] != float64(1) || por["Pendiente"] != float64(0) {
		t.Fatalf("resumen inesperado: %v", res)
	}
	// 5. Lo termino y deja de aparecer en "Leyendo".
	llamar(t, srv, "PUT", ruta+"/estado", `{"estado":"Terminado"}`)
	_, res = llamar(t, srv, "GET", "/estados/Leyendo/contenidos", "")
	if lista, _ := res["_lista"].([]any); len(lista) != 0 {
		t.Fatalf("no debería haber libros en Leyendo: %v", res)
	}
	// 6. Lo elimino y ya no se puede consultar.
	if codigo, _ = llamar(t, srv, "DELETE", ruta, ""); codigo != 200 {
		t.Fatalf("eliminar: código %d", codigo)
	}
	if codigo, _ = llamar(t, srv, "GET", ruta, ""); codigo != 404 {
		t.Fatalf("después de eliminar se esperaba 404, llegó %d", codigo)
	}
}

// TestErroresHTTP comprueba que cada error del catálogo se convierte en el código correcto.
func TestErroresHTTP(t *testing.T) {
	srv := nuevoServidorDePrueba()
	defer srv.Close()
	llamar(t, srv, "POST", "/contenidos", libroDracula)
	dracula := "/contenidos/" + url.PathEscape("Drácula")

	casos := []struct {
		nombre, metodo, ruta, cuerpo string
		esperado                     int
	}{
		{"título duplicado", "POST", "/contenidos", libroDracula, 409},
		{"duplicado con otras mayúsculas", "POST", "/contenidos", `{"tipo":"libro","titulo":"DRÁCULA","autor":"X","paginas":1}`, 409},
		{"tipo desconocido", "POST", "/contenidos", `{"tipo":"revista","titulo":"A","autor":"B"}`, 400},
		{"título vacío", "POST", "/contenidos", `{"tipo":"libro","titulo":"  ","autor":"B","paginas":10}`, 400},
		{"páginas en 0", "POST", "/contenidos", `{"tipo":"libro","titulo":"A","autor":"B","paginas":0}`, 400},
		{"minutos negativos", "POST", "/contenidos", `{"tipo":"audiolibro","titulo":"A","autor":"B","minutos":-5}`, 400},
		{"JSON roto", "POST", "/contenidos", `{"tipo":`, 400},
		{"campo desconocido", "POST", "/contenidos", `{"tipo":"libro","titulos":"A"}`, 400},
		{"consultar inexistente", "GET", "/contenidos/Nada", "", 404},
		{"eliminar inexistente", "DELETE", "/contenidos/Nada", "", 404},
		{"estado inválido", "PUT", dracula + "/estado", `{"estado":"Abandonado"}`, 400},
		{"cambiar estado de inexistente", "PUT", "/contenidos/Nada/estado", `{"estado":"Leyendo"}`, 404},
		{"filtrar por estado inválido", "GET", "/estados/Roto/contenidos", "", 400},
		{"editar sin datos", "PATCH", dracula, `{}`, 400},
		{"editar autor vacío", "PATCH", dracula, `{"autor":" "}`, 400},
		{"minutos en un libro", "PATCH", dracula, `{"minutos":30}`, 400},
		{"editar inexistente", "PATCH", "/contenidos/Nada", `{"autor":"X"}`, 404},
	}
	for _, c := range casos {
		codigo, res := llamar(t, srv, c.metodo, c.ruta, c.cuerpo)
		if codigo != c.esperado {
			t.Errorf("%s: código %d, se esperaba %d (%v)", c.nombre, codigo, c.esperado, res)
		}
		if _, hay := res["error"]; !hay && c.esperado >= 400 {
			t.Errorf("%s: la respuesta de error no trae el campo \"error\": %v", c.nombre, res)
		}
	}

	// Una edición inválida no debe dejar cambios a medias (autor válido + páginas inválidas).
	if codigo, _ := llamar(t, srv, "PATCH", dracula, `{"autor":"Otro","paginas":-1}`); codigo != 400 {
		t.Errorf("editar con páginas inválidas: código %d", codigo)
	}
	_, res := llamar(t, srv, "GET", dracula, "")
	if res["autor"] != "Bram Stoker" || res["paginas"] != float64(418) {
		t.Errorf("la edición fallida cambió datos: %v", res)
	}
}

// TestConcurrenciaCrear lanza 100 solicitudes a la vez, cada una con un título distinto.
// Al final deben existir las 100, ni una menos. Sin el candado, los append simultáneos
// se pisarían y se perderían libros (o el programa se caería); con -race se detecta.
func TestConcurrenciaCrear(t *testing.T) {
	srv := nuevoServidorDePrueba()
	defer srv.Close()
	const n = 100

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cuerpo := fmt.Sprintf(`{"tipo":"libro","titulo":"Libro %d","autor":"Autor","paginas":%d}`, i, i+1)
			if codigo, res := llamar(t, srv, "POST", "/contenidos", cuerpo); codigo != 201 {
				t.Errorf("Libro %d: código %d (%v)", i, codigo, res)
			}
		}(i)
	}
	wg.Wait()

	_, res := llamar(t, srv, "GET", "/resumen", "")
	if res["total"] != float64(n) {
		t.Fatalf("se esperaban %d libros y hay %v", n, res["total"])
	}
}

// TestConcurrenciaDuplicados manda 30 solicitudes simultáneas con el MISMO título.
// Debe ganar exactamente una (201) y las otras 29 recibir 409. Esto prueba que revisar
// el duplicado y agregar ocurren dentro del mismo candado.
func TestConcurrenciaDuplicados(t *testing.T) {
	srv := nuevoServidorDePrueba()
	defer srv.Close()
	const n = 30

	var creados, conflictos int
	var mu sync.Mutex // protege los contadores de ESTA prueba
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codigo, _ := llamar(t, srv, "POST", "/contenidos", libroDracula)
			mu.Lock()
			defer mu.Unlock()
			switch codigo {
			case 201:
				creados++
			case 409:
				conflictos++
			}
		}()
	}
	wg.Wait()
	if creados != 1 || conflictos != n-1 {
		t.Fatalf("creados=%d, conflictos=%d; se esperaba 1 y %d", creados, conflictos, n-1)
	}
}

// TestConcurrenciaMezcla mezcla lecturas y escrituras a la vez sobre los mismos libros:
// listar, consultar, cambiar estado, editar y resumen. No se revisa un resultado
// exacto; lo que se busca es que no haya errores 500, que el programa no se congele
// y que go test -race no reporte carreras.
func TestConcurrenciaMezcla(t *testing.T) {
	srv := nuevoServidorDePrueba()
	defer srv.Close()
	for i := 0; i < 5; i++ {
		llamar(t, srv, "POST", "/contenidos", fmt.Sprintf(`{"tipo":"libro","titulo":"L%d","autor":"A","paginas":10}`, i))
	}
	estados := []string{"Pendiente", "Leyendo", "Terminado"}

	var wg sync.WaitGroup
	for i := 0; i < 150; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			titulo := fmt.Sprintf("L%d", i%5)
			var codigo int
			switch i % 5 {
			case 0:
				codigo, _ = llamar(t, srv, "GET", "/contenidos", "")
			case 1:
				codigo, _ = llamar(t, srv, "GET", "/contenidos/"+titulo, "")
			case 2:
				codigo, _ = llamar(t, srv, "PUT", "/contenidos/"+titulo+"/estado", fmt.Sprintf(`{"estado":%q}`, estados[i%3]))
			case 3:
				codigo, _ = llamar(t, srv, "PATCH", "/contenidos/"+titulo, fmt.Sprintf(`{"paginas":%d}`, i+1))
			case 4:
				codigo, _ = llamar(t, srv, "GET", "/resumen", "")
			}
			if codigo != 200 {
				t.Errorf("solicitud %d: código %d", i, codigo)
			}
		}(i)
	}
	wg.Wait()
}

// TestPaginaInicio comprueba que en la dirección raíz se entrega la página HTML
// (sin ella, abrir http://localhost:8080 en el navegador daría 404) y que una
// dirección que no existe sigue dando 404.
func TestPaginaInicio(t *testing.T) {
	srv := nuevoServidorDePrueba()
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("GET /: código %d, Content-Type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	if !strings.Contains(buf.String(), "Mi Biblioteca Personal") {
		t.Errorf("la página no contiene el título esperado")
	}

	resp2, err := srv.Client().Get(srv.URL + "/no-existe")
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != 404 {
		t.Errorf("GET /no-existe: código %d, se esperaba 404", resp2.StatusCode)
	}
}
