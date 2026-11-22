package lectura

import (
	"errors"
	"testing"
)

// TestEsValido comprueba que solo los tres estados permitidos son válidos.
func TestEsValido(t *testing.T) {
	casos := []struct {
		estado Estado
		quiero bool
	}{
		{Pendiente, true},
		{Leyendo, true},
		{Terminado, true},
		{"Abandonado", false},
		{"", false},
	}
	for _, c := range casos {
		if got := c.estado.EsValido(); got != c.quiero {
			t.Errorf("Estado(%q).EsValido() = %v, quiero %v", c.estado, got, c.quiero)
		}
	}
}

// TestParseEstado comprueba que acepta mayúsculas/minúsculas y rechaza lo inventado.
func TestParseEstado(t *testing.T) {
	estado, err := ParseEstado("  leyendo ")
	if err != nil || estado != Leyendo {
		t.Fatalf("ParseEstado(\"  leyendo \") = %q, %v; quiero Leyendo sin error", estado, err)
	}
	_, err = ParseEstado("inventado")
	if !errors.Is(err, ErrEstadoInvalido) {
		t.Errorf("ParseEstado(\"inventado\") devolvió %v; quiero ErrEstadoInvalido", err)
	}
}
