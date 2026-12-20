package optativas

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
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
		"29611DC": guia(t, "29611DC"),
		"296113S": guia(t, "296113S"),
		"00000EE": "Evaluación ordinaria<td><p>Teoría</p></td><td><p>30%</p><td><p>Entregable 1</p></td><td><p>30%</p><td><p>Entregable 2</p></td><td><p>20%</p><td><p>Participación</p></td><td><p>20%</p>",
	})
	if err != nil {
		t.Fatalf("NewOfertaOptativas() = %v", err)
	}
	casos := map[string]struct {
		entreLasQueDudo []CodigoAsignatura
		esperado        []OptativaDeContinua
	}{
		"todas": {
			[]CodigoAsignatura{"296113F", "296113J", "29611FC", "29611DC", "296113S", "00000EE"},
			[]OptativaDeContinua{{"00000EE", 70, false}, {"29611FC", 70, false}, {"296113J", 65, true}, {"296113S", 60, true}, {"29611DC", 60, true}},
		},
		"solo las que duda": {
			[]CodigoAsignatura{"296113F", "296113J"},
			[]OptativaDeContinua{{"296113J", 65, true}},
		},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			if obtenido, err := oferta.OptativasDeContinua(caso.entreLasQueDudo); err != nil || !slices.Equal(obtenido, caso.esperado) {
				t.Errorf("OptativasDeContinua(%v) = %v, %v, se esperaba %v", caso.entreLasQueDudo, obtenido, err, caso.esperado)
			}
		})
	}
}

func TestOptativasDeContinuaOptativaNoOfertada(t *testing.T) {
	oferta, err := NewOfertaOptativas(map[CodigoAsignatura]string{"29611FC": guia(t, "29611FC")})
	if err != nil {
		t.Fatalf("NewOfertaOptativas() = %v", err)
	}

	if _, err := oferta.OptativasDeContinua([]CodigoAsignatura{"29611FC", "00000ZZ"}); !errors.Is(err, OptativaNoOfertadaError{Codigo: "00000ZZ"}) {
		t.Errorf("OptativasDeContinua() = %v, se esperaba que 00000ZZ no estuviera en la oferta", err)
	}
}

func TestNewOfertaOptativasGuiaInvalida(t *testing.T) {
	casos := map[string]struct {
		guia     string
		esperado error
	}{
		"actividad desconocida":                    {"Evaluación ordinaria<td><p>Examen oral</p></td><td><p>100%</p>", ActividadDesconocidaError{Actividad: "examen oral"}},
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

func TestOptativasDeContinuaConNotaMinima(t *testing.T) {
	casos := map[string]bool{
		"Es necesario que la nota de teoría y la de prácticas sea igual o superior a 4": true,
		"Hay que superar unos mínimos en teoría":                                        true,
		"Hay que sacar al menos un 4 en E1":                                             true,
		"La nota de teoría debe ser mayor o igual a 4":                                  true,
		"Se exige una nota mínima de 4 en teoría":                                       true,
		"Sin mínimos en prácticas. Hay que sacar al menos un 4 en teoría":               true,
		"Es imprescindible aprobar ambas partes (teoría y práctica)":                    true,
		"Hay que aprobar tanto la parte teórica como la parte práctica":                 true,
		"Hay que aprobar la teoría":                                                     true,
		"Para aprobar, sin contar la asistencia, hay que sacar al menos un 4 en teoría": true,
		"Sin mínimos en prácticas, pero hay que sacar al menos un 4 en teoría":          true,
		"Para aprobar la asignatura la teoría vale un 40 %":                             false,
		"Hay que sacar al menos un 4 en prácticas":                                      false,
		"Sin mínimos en teoría":                                                         false,
		"No se exige nota mínima en teoría":                                             false,
		"No se exigen mínimos en teoría":                                                false,
	}

	for frase, conNotaMinima := range casos {
		t.Run(frase, func(t *testing.T) {
			t.Parallel()
			oferta, err := NewOfertaOptativas(map[CodigoAsignatura]string{
				"00000AA": "Evaluación ordinaria<td><p>Teoría</p></td><td><p>40%</p><td><p>Prácticas de laboratorio</p></td><td><p>60%</p><p>E1. Examen de teoría</p><p>" + frase + "</p>Evaluación extraordinaria<td><p>Teoría</p></td><td><p>100%</p>",
			})
			if err != nil {
				t.Fatalf("NewOfertaOptativas() = %v", err)
			}
			esperado := []OptativaDeContinua{{"00000AA", 60, conNotaMinima}}

			if obtenido, err := oferta.OptativasDeContinua([]CodigoAsignatura{"00000AA"}); err != nil || !slices.Equal(obtenido, esperado) {
				t.Errorf("OptativasDeContinua() = %v, %v, se esperaba %v", obtenido, err, esperado)
			}
		})
	}
}
