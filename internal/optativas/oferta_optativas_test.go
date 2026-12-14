package optativas

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func guia(t *testing.T, codigo CodigoAsignatura) string {
	t.Helper()
	contenido, err := os.ReadFile(filepath.Join("testdata", string(codigo)+".html"))
	if err != nil {
		t.Fatalf("no se puede leer la guía de %s: %v", codigo, err)
	}
	return string(contenido)
}

func TestOptativasDeContinua(t *testing.T) {
	oferta, err := NewOfertaOptativas("2026/2027", map[CodigoAsignatura]string{
		"29611FC": guia(t, "29611FC"),
		"29611AB": guia(t, "29611AB"),
		"296113F": guia(t, "296113F"),
	})
	if err != nil {
		t.Fatalf("NewOfertaOptativas() = %v", err)
	}
	esperado := map[CodigoAsignatura]ResultadoContinua{
		"29611FC": SoloContinua,
		"29611AB": ContinuaConCondicionMinima,
	}

	if obtenido := oferta.OptativasDeContinua(); !maps.Equal(obtenido, esperado) {
		t.Errorf("OptativasDeContinua() = %v, se esperaba %v", obtenido, esperado)
	}
}

func TestNewOfertaOptativasGuiaInvalida(t *testing.T) {
	casos := map[string]struct {
		guia     string
		esperado error
	}{
		"actividad desconocida":  {"Evaluación ordinaria<td><p>Examen oral</p></td><td><p>100%</p>", ActividadDesconocidaError{Actividad: "Examen oral"}},
		"no suman 100":           {"Evaluación ordinaria<td><p>Teoría</p></td><td><p>80%</p>", PorcentajesNoSuman100Error{Suma: 80}},
		"sin evaluación":         {"", PorcentajesNoSuman100Error{Suma: 0}},
		"porcentaje mal escrito": {"Evaluación ordinaria<td><p>Teoría</p></td><td><p>1.2.3%</p>", strconv.ErrSyntax},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			_, err := NewOfertaOptativas("2026/2027", map[CodigoAsignatura]string{"00000AA": caso.guia})

			if !errors.Is(err, caso.esperado) {
				t.Errorf("NewOfertaOptativas() = %v, se esperaba %v", err, caso.esperado)
			}
		})
	}
}

func TestOptativasDeContinuaSinMinimos(t *testing.T) {
	frases := []string{
		"No se exigen mínimos en prácticas.",
		"No hay mínimos en prácticas.",
		"Las prácticas no tienen mínimos.",
		"Sin mínimos en prácticas.",
	}

	for _, frase := range frases {
		t.Run(frase, func(t *testing.T) {
			t.Parallel()
			oferta, err := NewOfertaOptativas("2026/2027", map[CodigoAsignatura]string{
				"00000AA": "Evaluación ordinaria<td><p>Teoría</p></td><td><p>40%</p><td><p>Prácticas</p></td><td><p>60%</p><p>" + frase + "</p>",
			})
			if err != nil {
				t.Fatalf("NewOfertaOptativas() = %v", err)
			}

			if obtenido := oferta.OptativasDeContinua()["00000AA"]; obtenido != SoloContinua {
				t.Errorf("OptativasDeContinua() = %v, se esperaba %v", obtenido, SoloContinua)
			}
		})
	}
}
