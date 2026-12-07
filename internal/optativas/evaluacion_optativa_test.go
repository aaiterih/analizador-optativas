package optativas

import (
	"errors"
	"testing"
)

func TestSuperaUmbralContinua(t *testing.T) {
	casos := map[string]struct {
		porcentajes map[TipoEvaluacion]float64
		esperado    bool
	}{
		"más del 50 % de continua": {map[TipoEvaluacion]float64{Teoria: 49, Practicas: 51}, true},
		"toda la nota de continua": {map[TipoEvaluacion]float64{Practicas: 100}, true},
		"justo el 50 %":            {map[TipoEvaluacion]float64{Teoria: 50, Practicas: 50}, false},
		"nada de continua":         {map[TipoEvaluacion]float64{Teoria: 100}, false},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			evaluacion := EvaluacionOptativa{porcentajes: caso.porcentajes}

			if obtenido := evaluacion.superaUmbralContinua(); obtenido != caso.esperado {
				t.Errorf("superaUmbralContinua() = %v, se esperaba %v", obtenido, caso.esperado)
			}
		})
	}
}

func TestNewEvaluacionOptativaPorcentajes(t *testing.T) {
	casos := map[string]struct {
		porcentajes map[TipoEvaluacion]float64
		esperado    error
	}{
		"suman 100":                {map[TipoEvaluacion]float64{Teoria: 60, Practicas: 40}, nil},
		"decimales que suman 100":  {map[TipoEvaluacion]float64{Teoria: 33.3, Practicas: 33.3, Trabajos: 33.4}, nil},
		"porcentaje negativo":      {map[TipoEvaluacion]float64{Teoria: 110, Practicas: -10}, ErrPorcentajeFueraDeRango},
		"porcentaje mayor que 100": {map[TipoEvaluacion]float64{Teoria: 150}, ErrPorcentajeFueraDeRango},
		"no suman 100":             {map[TipoEvaluacion]float64{Teoria: 50, Practicas: 30}, ErrPorcentajesNoSuman100},
		"sin ninguna parte":        {map[TipoEvaluacion]float64{}, ErrPorcentajesNoSuman100},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := newEvaluacionOptativa(caso.porcentajes)

			if !errors.Is(err, caso.esperado) {
				t.Errorf("se esperaba %v, se obtuvo %v", caso.esperado, err)
			}
		})
	}
}

func TestPorcentajeContinua(t *testing.T) {
	casos := map[string]struct {
		porcentajes map[TipoEvaluacion]float64
		esperado    float64
	}{
		"suma solo las partes de continua": {map[TipoEvaluacion]float64{Teoria: 45, Practicas: 30, Trabajos: 15, Entregables: 10}, 55},
		"solo teoría":                      {map[TipoEvaluacion]float64{Teoria: 100}, 0},
		"sin partes":                       {map[TipoEvaluacion]float64{}, 0},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			evaluacion := EvaluacionOptativa{porcentajes: caso.porcentajes}

			if obtenido := evaluacion.porcentajeContinua(); obtenido != caso.esperado {
				t.Errorf("porcentajeContinua() = %v, se esperaba %v", obtenido, caso.esperado)
			}
		})
	}
}

func TestPorcentajeContinuaNoModificaLaEvaluacion(t *testing.T) {
	evaluacion := EvaluacionOptativa{porcentajes: map[TipoEvaluacion]float64{Teoria: 60, Practicas: 40}}

	evaluacion.porcentajeContinua()

	if _, sigue := evaluacion.porcentajes[Teoria]; !sigue {
		t.Error("porcentajeContinua() ha borrado la teoría de la evaluación")
	}
}

func TestTieneCondicionMinima(t *testing.T) {
	casos := map[string]struct {
		partesConCondicion []TipoEvaluacion
		esperado           bool
	}{
		"sin condiciones":     {nil, false},
		"con una condición":   {[]TipoEvaluacion{Teoria}, true},
		"con dos condiciones": {[]TipoEvaluacion{Teoria, Practicas}, true},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			evaluacion := EvaluacionOptativa{partesConCondicion: caso.partesConCondicion}

			if obtenido := evaluacion.tieneCondicionMinima(); obtenido != caso.esperado {
				t.Errorf("tieneCondicionMinima() = %v, se esperaba %v", obtenido, caso.esperado)
			}
		})
	}
}

func TestNewEvaluacionOptativaNoDependeDeLosMapasOriginales(t *testing.T) {
	porcentajes := map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}
	evaluacion, err := newEvaluacionOptativa(porcentajes)
	if err != nil {
		t.Fatalf("no se esperaba un error: %v", err)
	}

	porcentajes[Practicas] = 0

	if obtenido := evaluacion.porcentajeContinua(); obtenido != 60 {
		t.Errorf("porcentajeContinua() = %v tras cambiar el mapa original, se esperaba 60", obtenido)
	}
}

func TestResultadoContinua(t *testing.T) {
	casos := map[string]struct {
		evaluacion EvaluacionOptativa
		esperado   ResultadoContinua
	}{
		"examen": {
			EvaluacionOptativa{porcentajes: map[TipoEvaluacion]float64{Teoria: 70, Practicas: 30}},
			NoEsContinua,
		},
		"continua con nota mínima": {
			EvaluacionOptativa{
				porcentajes:        map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60},
				partesConCondicion: []TipoEvaluacion{Teoria},
			},
			ContinuaConCondicionMinima,
		},
		"solo continua": {
			EvaluacionOptativa{porcentajes: map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}},
			SoloContinua,
		},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			if obtenido := caso.evaluacion.resultadoContinua(); obtenido != caso.esperado {
				t.Errorf("resultadoContinua() = %v, se esperaba %v", obtenido, caso.esperado)
			}
		})
	}
}

func TestNewEvaluacionOptativaCondicionSobreParteInexistente(t *testing.T) {
	_, err := newEvaluacionOptativa(map[TipoEvaluacion]float64{Teoria: 100}, Practicas)

	if !errors.Is(err, ErrCondicionSobreParteInexistente) {
		t.Errorf("se esperaba %v, se obtuvo %v", ErrCondicionSobreParteInexistente, err)
	}
}
