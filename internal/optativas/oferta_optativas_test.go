package optativas

import (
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

func TestOptativasDeContinua(t *testing.T) {
	oferta := NewOfertaOptativas("2025-2026", map[CodigoAsignatura]EvaluacionOptativa{
		"continua": evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}, nil),
		"continua-con-nota-minima": evaluacionValida(t,
			map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60},
			map[TipoEvaluacion]CondicionMinima{Teoria: {tipo: NotaMinima, notaMinima: nota(5)}}),
		"examen": evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 70, Practicas: 30}, nil),
	})
	esperado := map[CodigoAsignatura]ResultadoContinua{
		"continua":                 SoloContinua,
		"continua-con-nota-minima": ContinuaConCondicionMinima,
	}

	if obtenido := oferta.OptativasDeContinua(); !maps.Equal(obtenido, esperado) {
		t.Errorf("OptativasDeContinua() = %v, se esperaba %v", obtenido, esperado)
	}
}

func TestOptativasDeContinuaOfertaVacia(t *testing.T) {
	oferta := NewOfertaOptativas("2025-2026", nil)

	if obtenido := oferta.OptativasDeContinua(); len(obtenido) != 0 {
		t.Errorf("OptativasDeContinua() = %v, se esperaba una oferta sin optativas", obtenido)
	}
}

func TestNuevaOfertaOptativasNoDependeDelMapaOriginal(t *testing.T) {
	evaluaciones := map[CodigoAsignatura]EvaluacionOptativa{
		"continua": evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}, nil),
	}
	oferta := NewOfertaOptativas("2025-2026", evaluaciones)

	delete(evaluaciones, "continua")

	if obtenido := oferta.OptativasDeContinua(); len(obtenido) != 1 {
		t.Errorf("OptativasDeContinua() = %v tras cambiar el mapa original, se esperaba que siguiera la optativa", obtenido)
	}
}