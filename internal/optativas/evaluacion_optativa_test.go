package optativas

import (
	"errors"
	"testing"
)

func evaluacionValida(t *testing.T, porcentajes map[TipoEvaluacion]float64, partesConCondicion ...TipoEvaluacion) EvaluacionOptativa {
	t.Helper()
	evaluacion, err := newEvaluacionOptativa(porcentajes, partesConCondicion...)
	if err != nil {
		t.Fatalf("no se esperaba un error al crear la evaluación: %v", err)
	}
	return evaluacion
}

func TestNewEvaluacionOptativaErrores(t *testing.T) {
	casos := map[string]struct {
		porcentajes        map[TipoEvaluacion]float64
		partesConCondicion []TipoEvaluacion
		esperado           error
	}{
		"suman 100":                  {map[TipoEvaluacion]float64{Teoria: 60, Practicas: 40}, nil, nil},
		"decimales que suman 100":    {map[TipoEvaluacion]float64{Teoria: 33.3, Practicas: 33.3, Trabajos: 33.4}, nil, nil},
		"porcentaje negativo":        {map[TipoEvaluacion]float64{Teoria: 110, Practicas: -10}, nil, PorcentajeFueraDeRangoError{Parte: Practicas, Porcentaje: -10}},
		"porcentaje mayor que 100":   {map[TipoEvaluacion]float64{Teoria: 150}, nil, PorcentajeFueraDeRangoError{Parte: Teoria, Porcentaje: 150}},
		"no suman 100":               {map[TipoEvaluacion]float64{Teoria: 50, Practicas: 30}, nil, PorcentajesNoSuman100Error{Suma: 80}},
		"sin ninguna parte":          {map[TipoEvaluacion]float64{}, nil, PorcentajesNoSuman100Error{Suma: 0}},
		"condición sobre una parte":  {map[TipoEvaluacion]float64{Teoria: 100}, []TipoEvaluacion{Teoria}, nil},
		"condición sobre otra parte": {map[TipoEvaluacion]float64{Teoria: 100}, []TipoEvaluacion{Practicas}, CondicionSobreParteInexistenteError{Parte: Practicas}},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := newEvaluacionOptativa(caso.porcentajes, caso.partesConCondicion...)

			if !errors.Is(err, caso.esperado) {
				t.Errorf("se esperaba %v, se obtuvo %v", caso.esperado, err)
			}
		})
	}
}

func TestNewEvaluacionOptativaNoDependeDeLosMapasOriginales(t *testing.T) {
	porcentajes := map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}
	evaluacion := evaluacionValida(t, porcentajes)

	porcentajes[Practicas] = 0

	if !evaluacion.superaUmbralContinua() {
		t.Error("la evaluación ha cambiado al cambiar el mapa original")
	}
}

func TestSuperaUmbralContinua(t *testing.T) {
	casos := map[string]struct {
		porcentajes map[TipoEvaluacion]float64
		esperado    bool
	}{
		"más del 50 % de continua":  {map[TipoEvaluacion]float64{Teoria: 49, Practicas: 51}, true},
		"varias partes de continua": {map[TipoEvaluacion]float64{Teoria: 45, Practicas: 30, Trabajos: 15, Entregables: 10}, true},
		"justo el 50 %":             {map[TipoEvaluacion]float64{Teoria: 50, Practicas: 50}, false},
		"nada de continua":          {map[TipoEvaluacion]float64{Teoria: 100}, false},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			if obtenido := evaluacionValida(t, caso.porcentajes).superaUmbralContinua(); obtenido != caso.esperado {
				t.Errorf("superaUmbralContinua() = %v, se esperaba %v", obtenido, caso.esperado)
			}
		})
	}
}

func TestResultadoContinua(t *testing.T) {
	continua := map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}
	casos := map[string]struct {
		evaluacion EvaluacionOptativa
		esperado   ResultadoContinua
	}{
		"examen":                     {evaluacionValida(t, map[TipoEvaluacion]float64{Teoria: 70, Practicas: 30}), NoEsContinua},
		"continua con una condición": {evaluacionValida(t, continua, Teoria), ContinuaConCondicionMinima},
		"solo continua":              {evaluacionValida(t, continua), SoloContinua},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			if obtenido := caso.evaluacion.resultadoContinua(); obtenido != caso.esperado {
				t.Errorf("resultadoContinua() = %v, se esperaba %v", obtenido, caso.esperado)
			}
		})
	}
}
