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
	oferta, err := NewOfertaOptativas(map[CodigoAsignatura]string{
		"29611FC": guia(t, "29611FC"),
		"296113F": guia(t, "296113F"),
		"296113J": guia(t, "296113J"),
		"00000EE": "Evaluación ordinaria<td><p>Teoría</p></td><td><p>40%</p><td><p>Entregable 1</p></td><td><p>20%</p><td><p>Entregable 2</p></td><td><p>20%</p><td><p>Participación</p></td><td><p>20%</p>",
	})
	if err != nil {
		t.Fatalf("NewOfertaOptativas() = %v", err)
	}
	esperado := map[CodigoAsignatura]ResultadoContinua{
		"29611FC": SoloContinua,
		"296113J": ContinuaConCondicionMinima,
		"00000EE": SoloContinua,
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
		"actividad desconocida":                    {"Evaluación ordinaria<td><p>Examen oral</p></td><td><p>100%</p>", ActividadDesconocidaError{Actividad: "Examen oral"}},
		"porcentaje mal escrito":                   {"Evaluación ordinaria<td><p>Teoría</p></td><td><p>1.2.3%</p>", strconv.ErrSyntax},
		"condición sobre una parte sin porcentaje": {"Evaluación ordinaria<td><p>Teoría</p></td><td><p>100%</p><p>Hay que sacar al menos un 4 en prácticas.</p>", CondicionSobreParteInexistenteError{Parte: Practicas}},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			_, err := NewOfertaOptativas(map[CodigoAsignatura]string{"00000AA": caso.guia})

			var guiaInvalida GuiaInvalidaError
			if !errors.As(err, &guiaInvalida) || guiaInvalida.Codigo != "00000AA" || !errors.Is(err, caso.esperado) {
				t.Errorf("NewOfertaOptativas() = %v, se esperaba %v en la guía de 00000AA", err, caso.esperado)
			}
		})
	}
}

func TestOptativasDeContinuaSegunLosMinimos(t *testing.T) {
	casos := map[string]ResultadoContinua{
		"Hay que superar unos mínimos en prácticas.":                                ContinuaConCondicionMinima,
		"Sin mínimos en prácticas.":                                                 SoloContinua,
		"No se exige nota mínima en prácticas.":                                     SoloContinua,
		"La nota de prácticas debe ser mayor o igual a 4.":                          ContinuaConCondicionMinima,
		"La nota de prácticas debe ser igual o superior a 4.":                       ContinuaConCondicionMinima,
		"Se exige una nota mínima de 4 en prácticas.":                               ContinuaConCondicionMinima,
		"No se exigen mínimos en teoría. Hay que sacar al menos un 4 en prácticas.": ContinuaConCondicionMinima,
	}

	for frase, esperado := range casos {
		t.Run(frase, func(t *testing.T) {
			t.Parallel()
			oferta, err := NewOfertaOptativas(map[CodigoAsignatura]string{
				"00000AA": "Evaluación ordinaria<td><p>Teoría</p></td><td><p>40%</p><td><p>Prácticas</p></td><td><p>60%</p><p>" + frase + "</p>",
			})
			if err != nil {
				t.Fatalf("NewOfertaOptativas() = %v", err)
			}

			if obtenido := oferta.OptativasDeContinua()["00000AA"]; obtenido != esperado {
				t.Errorf("OptativasDeContinua() = %v, se esperaba %v", obtenido, esperado)
			}
		})
	}
}
