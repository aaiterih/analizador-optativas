package optativas

import (
	"errors"
	"maps"
	"testing"
)

func evaluacionValida(t *testing.T, porcentajes map[TipoEvaluacion]float64, condiciones map[TipoEvaluacion]CondicionMinima) EvaluacionOptativa {
	t.Helper()
	evaluacion, err := NewEvaluacionOptativa(porcentajes, condiciones)
	if err != nil {
		t.Fatalf("no se esperaba un error al crear la evaluación: %v", err)
	}
	return evaluacion
}

func ofertaCon(t *testing.T, evaluaciones map[CodigoAsignatura]EvaluacionOptativa) *OfertaOptativas {
	t.Helper()
	oferta := NewOfertaOptativas("2025-2026")
	for codigo, evaluacion := range evaluaciones {
		if err := oferta.IncorporarEvaluacion(codigo, evaluacion); err != nil {
			t.Fatalf("no se esperaba un error al incorporar %s: %v", codigo, err)
		}
	}
	return oferta
}

func TestIncorporarEvaluacionRepetida(t *testing.T) {
	oferta := ofertaCon(t, map[CodigoAsignatura]EvaluacionOptativa{
		"00000AA": evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}, nil),
	})

	err := oferta.IncorporarEvaluacion("00000AA", evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 70, Practicas: 30}, nil))

	if !errors.Is(err, ErrOptativaRepetida) {
		t.Errorf("IncorporarEvaluacion() = %v, se esperaba %v", err, ErrOptativaRepetida)
	}
	if obtenido := oferta.OptativasDeContinua()["00000AA"]; obtenido != SoloContinua {
		t.Errorf("la evaluación incorporada primero ha cambiado a %v, se esperaba %v", obtenido, SoloContinua)
	}
}

func TestOptativasDeContinua(t *testing.T) {
	oferta := ofertaCon(t, map[CodigoAsignatura]EvaluacionOptativa{
		"00000AA": evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}, nil),
		"00000AB": evaluacionValida(t,
			map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60},
			map[TipoEvaluacion]CondicionMinima{Teoria: condicionNotaMinima(t, 5)}),
		"00000AC": evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 70, Practicas: 30}, nil),
	})
	esperado := map[CodigoAsignatura]ResultadoContinua{
		"00000AA": SoloContinua,
		"00000AB": ContinuaConCondicionMinima,
	}

	if obtenido := oferta.OptativasDeContinua(); !maps.Equal(obtenido, esperado) {
		t.Errorf("OptativasDeContinua() = %v, se esperaba %v", obtenido, esperado)
	}
}

func TestOptativasDeContinuaOfertaVacia(t *testing.T) {
	oferta := NewOfertaOptativas("2025-2026")

	if obtenido := oferta.OptativasDeContinua(); len(obtenido) != 0 {
		t.Errorf("OptativasDeContinua() = %v, se esperaba una oferta sin optativas", obtenido)
	}
}

func TestOptativasDeContinuaGuiasReales(t *testing.T) {
	oferta := ofertaCon(t, map[CodigoAsignatura]EvaluacionOptativa{
		"29611FC": evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 30, Practicas: 60, Participacion: 10}, nil),
		"29611AB": evaluacionValida(t,
			map[TipoEvaluacion]float64{Teoria: 45, Practicas: 45, Participacion: 10},
			map[TipoEvaluacion]CondicionMinima{
				Teoria:    condicionNotaMinima(t, 5),
				Practicas: condicionNotaMinima(t, 5),
			}),
	})
	esperado := map[CodigoAsignatura]ResultadoContinua{
		"29611FC": SoloContinua,
		"29611AB": ContinuaConCondicionMinima,
	}

	if obtenido := oferta.OptativasDeContinua(); !maps.Equal(obtenido, esperado) {
		t.Errorf("OptativasDeContinua() = %v, se esperaba %v", obtenido, esperado)
	}
}
