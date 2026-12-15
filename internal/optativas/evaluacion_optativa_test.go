package optativas

import (
	"errors"
	"testing"
)

func TestNewEvaluacionOptativaErrores(t *testing.T) {
	casos := map[string]struct {
		porcentajes map[TipoEvaluacion]float64
		esperado    error
	}{
		"decimales que suman 100":  {map[TipoEvaluacion]float64{Teoria: 33.3, Practicas: 33.3, Trabajos: 33.4}, nil},
		"porcentaje negativo":      {map[TipoEvaluacion]float64{Teoria: 110, Practicas: -10}, PorcentajeFueraDeRangoError{Parte: Practicas, Porcentaje: -10}},
		"porcentaje mayor que 100": {map[TipoEvaluacion]float64{Teoria: 150}, PorcentajeFueraDeRangoError{Parte: Teoria, Porcentaje: 150}},
		"no suman 100":             {map[TipoEvaluacion]float64{Teoria: 50, Practicas: 30}, PorcentajesNoSuman100Error{Suma: 80}},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			_, err := newEvaluacionOptativa(caso.porcentajes, nil)

			if !errors.Is(err, caso.esperado) {
				t.Errorf("se esperaba %v, se obtuvo %v", caso.esperado, err)
			}
		})
	}
}
