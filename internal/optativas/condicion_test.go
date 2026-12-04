package optativas

import (
	"errors"
	"math"
	"testing"
)

func condicionNotaMinima(t *testing.T, nota float64) CondicionMinima {
	t.Helper()
	condicion, err := NewCondicionNotaMinima(nota)
	if err != nil {
		t.Fatalf("no se esperaba un error al crear la nota mínima: %v", err)
	}
	return condicion
}

func TestNewEvaluacionOptativaCondiciones(t *testing.T) {
	casos := map[string]struct {
		condicion CondicionMinima
		esperado  error
	}{
		"nota mínima de 5":  {condicionNotaMinima(t, 5), nil},
		"aprobar una parte": {NewCondicionAprobarParte(), nil},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			condiciones := map[TipoEvaluacion]CondicionMinima{Teoria: caso.condicion}

			_, err := NewEvaluacionOptativa(map[TipoEvaluacion]float64{Teoria: 100}, condiciones)

			if !errors.Is(err, caso.esperado) {
				t.Errorf("se esperaba %v, se obtuvo %v", caso.esperado, err)
			}
		})
	}
}

func TestNewEvaluacionOptativaCondicionSobreParteInexistente(t *testing.T) {
	porcentajes := map[TipoEvaluacion]float64{Teoria: 100}
	condiciones := map[TipoEvaluacion]CondicionMinima{Practicas: NewCondicionAprobarParte()}

	_, err := NewEvaluacionOptativa(porcentajes, condiciones)

	if !errors.Is(err, ErrCondicionSobreParteInexistente) {
		t.Errorf("se esperaba ErrCondicionSobreParteInexistente, se obtuvo %v", err)
	}
}

func TestNewCondicionNotaMinima(t *testing.T) {
	casos := map[string]struct {
		nota     float64
		esperado error
	}{
		"nota de 5":     {5, nil},
		"nota de 0":     {0, nil},
		"nota de 10":    {10, nil},
		"nota negativa": {-1, ErrNotaMinimaInvalida},
		"nota de 12":    {12, ErrNotaMinimaInvalida},
		"nota NaN":      {math.NaN(), ErrNotaMinimaInvalida},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := NewCondicionNotaMinima(caso.nota)

			if !errors.Is(err, caso.esperado) {
				t.Errorf("se esperaba %v, se obtuvo %v", caso.esperado, err)
			}
		})
	}
}

func TestNewCondicionAprobarParte(t *testing.T) {
	condicion := NewCondicionAprobarParte()

	if condicion.tipo != AprobarParte || condicion.notaMinima != nil {
		t.Errorf("NewCondicionAprobarParte() = %+v, se esperaba aprobar una parte sin nota", condicion)
	}
}
