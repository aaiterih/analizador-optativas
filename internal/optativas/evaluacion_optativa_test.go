package optativas

import (
	"errors"
	"testing"
)

func TestNewEvaluacionOptativaErrores(t *testing.T) {
	casos := map[string]struct {
		porcentajes map[TipoEvaluacion]float64
		condiciones map[TipoEvaluacion]CondicionMinima
		esperado    error
	}{
		"suman 100":                  {map[TipoEvaluacion]float64{Teoria: 60, Practicas: 40}, nil, nil},
		"decimales que suman 100":    {map[TipoEvaluacion]float64{Teoria: 33.3, Practicas: 33.3, Trabajos: 33.4}, nil, nil},
		"porcentaje negativo":        {map[TipoEvaluacion]float64{Teoria: 110, Practicas: -10}, nil, PorcentajeFueraDeRangoError{Parte: Practicas, Porcentaje: -10}},
		"porcentaje mayor que 100":   {map[TipoEvaluacion]float64{Teoria: 150}, nil, PorcentajeFueraDeRangoError{Parte: Teoria, Porcentaje: 150}},
		"no suman 100":               {map[TipoEvaluacion]float64{Teoria: 50, Practicas: 30}, nil, PorcentajesNoSuman100Error{Suma: 80}},
		"sin ninguna parte":          {map[TipoEvaluacion]float64{}, nil, PorcentajesNoSuman100Error{Suma: 0}},
		"condición sobre una parte":  {map[TipoEvaluacion]float64{Teoria: 100}, map[TipoEvaluacion]CondicionMinima{Teoria: {tipo: AprobarParte}}, nil},
		"condición sobre otra parte": {map[TipoEvaluacion]float64{Teoria: 100}, map[TipoEvaluacion]CondicionMinima{Practicas: {tipo: AprobarParte}}, CondicionSobreParteInexistenteError{Parte: Practicas}},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			_, err := newEvaluacionOptativa(caso.porcentajes, caso.condiciones)

			if !errors.Is(err, caso.esperado) {
				t.Errorf("se esperaba %v, se obtuvo %v", caso.esperado, err)
			}
		})
	}
}
