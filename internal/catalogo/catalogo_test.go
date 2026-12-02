package catalogo

import (
	"errors"
	"testing"

	"mi-biblioteca-personal/internal/lectura"
)

func TestConstructores(t *testing.T) {
	libro, err := NewLibro("  Drácula ", "Bram Stoker", 300)
	if err != nil {
		t.Fatalf("NewLibro válido devolvió error: %v", err)
	}
	if libro.Titulo() != "Drácula" {
		t.Errorf("el título debería quedar sin espacios, quedó %q", libro.Titulo())
	}
	if libro.Estado() != lectura.Pendiente {
		t.Errorf("un libro nuevo debe ser Pendiente, es %q", libro.Estado())
	}

	if _, err := NewLibro("", "Autor", 10); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("título vacío: esperaba ErrDatosInvalidos, obtuve %v", err)
	}
	if _, err := NewLibro("Titulo", "", 10); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("autor vacío: esperaba ErrDatosInvalidos, obtuve %v", err)
	}
	if _, err := NewLibro("Titulo", "Autor", 0); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("0 páginas: esperaba ErrDatosInvalidos, obtuve %v", err)
	}
	if _, err := NewAudiolibro("Titulo", "Autor", -5); !errors.Is(err, ErrDatosInvalidos) {
		t.Errorf("minutos negativos: esperaba ErrDatosInvalidos, obtuve %v", err)
	}
}

func TestSettersValidan(t *testing.T) {
	libro, _ := NewLibro("Drácula", "Bram Stoker", 300)

	if err := libro.SetEstado("Recién empezando"); !errors.Is(err, lectura.ErrEstadoInvalido) {
		t.Errorf("SetEstado inválido: esperaba ErrEstadoInvalido, obtuve %v", err)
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
		t.Errorf("SetTitulo vacío: esperaba ErrDatosInvalidos, obtuve %v", err)
	}
	if libro.Titulo() != "Drácula" {
		t.Errorf("un título inválido no debe cambiar el título, quedó %q", libro.Titulo())
	}
}

func TestPolimorfismo(t *testing.T) {
	b := NewBiblioteca()
	libro, _ := NewLibro("Drácula", "Bram Stoker", 300)
	audio, _ := NewAudiolibro("Ana Karenina", "Tolstoi", 60)

	if err := b.Agregar(libro); err != nil {
		t.Fatal(err)
	}
	if err := b.Agregar(audio); err != nil {
		t.Fatal(err)
	}

	lineas := b.Listar()
	if len(lineas) != 2 {
		t.Fatalf("esperaba 2 líneas, obtuve %d", len(lineas))
	}
	if lineas[0] != "Libro: Drácula - Bram Stoker - Pendiente (300 páginas)" {
		t.Errorf("descripción de Libro inesperada: %q", lineas[0])
	}
	if lineas[1] != "Audiolibro: Ana Karenina - Tolstoi - Pendiente (1 h 00 min)" {
		t.Errorf("descripción de Audiolibro inesperada: %q", lineas[1])
	}
}

func TestBiblioteca(t *testing.T) {
	b := NewBiblioteca()
	libro, _ := NewLibro("Drácula", "Bram Stoker", 300)
	_ = b.Agregar(libro)

	// No debe permitir duplicados sin importar mayúsculas
	repetido, _ := NewLibro("DRÁCULA", "Otro", 10)
	if err := b.Agregar(repetido); !errors.Is(err, ErrDuplicado) {
		t.Errorf("duplicado: esperaba ErrDuplicado, obtuve %v", err)
	}
	if b.Total() != 1 {
		t.Errorf("tras un duplicado el total debe seguir en 1, es %d", b.Total())
	}

	// Buscar devuelve referencia al mismo objeto en la biblioteca
	encontrado, err := b.Buscar("drácula")
	if err != nil {
		t.Fatalf("Buscar devolvió error: %v", err)
	}
	if err := encontrado.SetEstado(lectura.Terminado); err != nil {
		t.Fatal(err)
	}
	cantidad, err := b.ContarPorEstado(lectura.Terminado)
	if err != nil || cantidad != 1 {
		t.Errorf("ContarPorEstado(Terminado) = %d, %v; esperaba 1", cantidad, err)
	}
	lista, _ := b.PorEstado(lectura.Terminado)
	if len(lista) != 1 || lista[0] != "Drácula - Bram Stoker" {
		t.Errorf("PorEstado(Terminado) = %v", lista)
	}
	if _, err := b.PorEstado("Invalido"); !errors.Is(err, lectura.ErrEstadoInvalido) {
		t.Errorf("PorEstado inválido: esperaba ErrEstadoInvalido, obtuve %v", err)
	}

	// El resumen siempre incluye los tres estados
	resumen := b.Resumen()
	if resumen[lectura.Terminado] != 1 || resumen[lectura.Pendiente] != 0 || len(resumen) != 3 {
		t.Errorf("resumen inesperado: %v", resumen)
	}

	// Eliminar y verificar que ya no exista
	if err := b.Eliminar("Drácula"); err != nil {
		t.Fatalf("Eliminar devolvió error: %v", err)
	}
	if _, err := b.Buscar("Drácula"); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("tras eliminar, Buscar debe devolver ErrNoEncontrado, obtuve %v", err)
	}
	if err := b.Eliminar("Drácula"); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("eliminar dos veces: esperaba ErrNoEncontrado, obtuve %v", err)
	}
}
