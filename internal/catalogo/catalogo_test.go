package catalogo

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"mi-biblioteca-personal/internal/lectura"
)

// TestConstructores comprueba que los constructores validan y dejan el libro listo.
func TestConstructores(t *testing.T) {
	libro, err := NewLibro("  Don Quijote ", "Cervantes", 863)
	if err != nil {
		t.Fatalf("NewLibro válido devolvió error: %v", err)
	}
	if libro.Titulo() != "Don Quijote" {
		t.Errorf("el título debería quedar sin espacios, quedó %q", libro.Titulo())
	}
	if libro.Estado() != lectura.Pendiente {
		t.Errorf("un libro nuevo debe ser Pendiente, es %q", libro.Estado())
	}

	// Cada uno de estos datos es inválido y debe devolver ErrDatosInvalidos.
	if _, err := NewLibro("", "Autor", 10); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("título vacío: quiero ErrDatosInvalidos, obtuve %v", err)
	}
	if _, err := NewLibro("Titulo", "", 10); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("autor vacío: quiero ErrDatosInvalidos, obtuve %v", err)
	}
	if _, err := NewLibro("Titulo", "Autor", 0); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("0 páginas: quiero ErrDatosInvalidos, obtuve %v", err)
	}
	if _, err := NewAudiolibro("Titulo", "Autor", -5); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("minutos negativos: quiero ErrDatosInvalidos, obtuve %v", err)
	}
}

// TestSettersValidan comprueba que los setters rechazan datos inválidos y NO cambian el valor.
func TestSettersValidan(t *testing.T) {
	libro, _ := NewLibro("Don Quijote", "Cervantes", 863)

	if err := libro.SetEstado("Abandonado"); !errors.Is(err, lectura.ErrEstadoInvalido) {
		t.Errorf("SetEstado inválido: quiero ErrEstadoInvalido, obtuve %v", err)
	}
	if libro.Estado() != lectura.Pendiente {
		t.Errorf("un estado inválido no debe cambiar el estado, quedó %q", libro.Estado())
	}

	if err := libro.SetEstado(lectura.Leyendo); err != nil {
		t.Fatalf("SetEstado válido devolvió error: %v", err)
	}
	if libro.Estado() != lectura.Leyendo {
		t.Errorf("el estado debería ser Leyendo, es %q", libro.Estado())
	}

	if err := libro.SetTitulo("   "); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("SetTitulo vacío: quiero ErrDatosInvalidos, obtuve %v", err)
	}
	if libro.Titulo() != "Don Quijote" {
		t.Errorf("un título inválido no debe cambiar el título, quedó %q", libro.Titulo())
	}
}

// TestPolimorfismo comprueba que la Biblioteca trata igual a Libro y Audiolibro
// pero cada uno se describe a su manera.
func TestPolimorfismo(t *testing.T) {
	b := NewBiblioteca()
	libro, _ := NewLibro("Don Quijote", "Cervantes", 863)
	audio, _ := NewAudiolibro("Sapiens", "Harari", 90)
	if err := b.Agregar(libro); err != nil {
		t.Fatal(err)
	}
	if err := b.Agregar(audio); err != nil {
		t.Fatal(err)
	}

	lineas := b.Listar()
	if len(lineas) != 2 {
		t.Fatalf("quiero 2 líneas, obtuve %d", len(lineas))
	}
	if lineas[0] != "Libro: Don Quijote - Cervantes - Pendiente (863 páginas)" {
		t.Errorf("descripción de Libro inesperada: %q", lineas[0])
	}
	if lineas[1] != "Audiolibro: Sapiens - Harari - Pendiente (1 h 30 min)" {
		t.Errorf("descripción de Audiolibro inesperada: %q", lineas[1])
	}
}

// TestBiblioteca recorre agregar, duplicado, buscar, cambiar estado, consultar, contar y eliminar.
func TestBiblioteca(t *testing.T) {
	b := NewBiblioteca()
	libro, _ := NewLibro("Don Quijote", "Cervantes", 863)
	_ = b.Agregar(libro)

	// Un título repetido (sin importar mayúsculas) no se puede agregar.
	repetido, _ := NewLibro("DON QUIJOTE", "Otro", 10)
	if err := b.Agregar(repetido); !errors.Is(err, ErrDuplicado) {
		t.Errorf("duplicado: quiero ErrDuplicado, obtuve %v", err)
	}
	if b.Total() != 1 {
		t.Errorf("tras un duplicado el total debe seguir en 1, es %d", b.Total())
	}

	// Buscar devuelve el MISMO libro, así que cambiarle el estado se refleja en la biblioteca.
	encontrado, err := b.Buscar("don quijote")
	if err != nil {
		t.Fatalf("Buscar devolvió error: %v", err)
	}
	if err := encontrado.SetEstado(lectura.Terminado); err != nil {
		t.Fatal(err)
	}
	cantidad, err := b.ContarPorEstado(lectura.Terminado)
	if err != nil || cantidad != 1 {
		t.Errorf("ContarPorEstado(Terminado) = %d, %v; quiero 1", cantidad, err)
	}
	lista, _ := b.PorEstado(lectura.Terminado)
	if len(lista) != 1 || lista[0] != "Don Quijote - Cervantes" {
		t.Errorf("PorEstado(Terminado) = %v", lista)
	}
	if _, err := b.PorEstado("Abandonado"); !errors.Is(err, lectura.ErrEstadoInvalido) {
		t.Errorf("PorEstado inválido: quiero ErrEstadoInvalido, obtuve %v", err)
	}

	// El resumen siempre trae los tres estados.
	resumen := b.Resumen()
	if resumen[lectura.Terminado] != 1 || resumen[lectura.Pendiente] != 0 || len(resumen) != 3 {
		t.Errorf("resumen inesperado: %v", resumen)
	}

	// Eliminar y comprobar que ya no existe.
	if err := b.Eliminar("Don Quijote"); err != nil {
		t.Fatalf("Eliminar devolvió error: %v", err)
	}
	if _, err := b.Buscar("Don Quijote"); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("tras eliminar, Buscar debe devolver ErrNoEncontrado, obtuve %v", err)
	}
	if err := b.Eliminar("Don Quijote"); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("eliminar dos veces: quiero ErrNoEncontrado, obtuve %v", err)
	}
}

// TestBibliotecaConcurrente usa la Biblioteca directamente desde muchas goroutines
// a la vez (sin pasar por la web). Con go test -race se comprueba que el candado
// protege el slice: sin él, este test falla o el detector de carreras lo reporta.
func TestBibliotecaConcurrente(t *testing.T) {
	b := NewBiblioteca()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			l, err := NewLibro(fmt.Sprintf("Libro %d", i), "Autor", 10)
			if err != nil {
				t.Errorf("NewLibro: %v", err)
				return
			}
			if err := b.Agregar(l); err != nil {
				t.Errorf("Agregar: %v", err)
			}
			_ = b.Listar()
			_, _ = b.CambiarEstado(l.Titulo(), lectura.Leyendo)
			_ = b.Resumen()
		}(i)
	}
	wg.Wait()
	if b.Total() != 50 {
		t.Fatalf("Total = %d, se esperaban 50", b.Total())
	}
	if n, _ := b.ContarPorEstado(lectura.Leyendo); n != 50 {
		t.Fatalf("en Leyendo hay %d, se esperaban 50", n)
	}
}
