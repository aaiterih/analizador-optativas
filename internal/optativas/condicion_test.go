package optativas

import (
	"errors"
	"testing"
)

func nota(valor float64) *float64 {
	return &valor
}

func TestNewEvaluacionOptativaCondiciones(t *testing.T) {
	casos := map[string]struct {
		condicion CondicionMinima
		esperado  error
	}{
		"nota mínima de 5":           {CondicionMinima{tipo: NotaMinima, notaMinima: nota(5)}, nil},
		"aprobar una parte sin nota": {CondicionMinima{tipo: AprobarParte}, nil},
		"aprobar una parte con nota": {CondicionMinima{tipo: AprobarParte, notaMinima: nota(5)}, ErrAprobarParteConNota},
		"nota mínima sin nota":       {CondicionMinima{tipo: NotaMinima}, ErrNotaMinimaInvalida},
		"nota mínima de 12":          {CondicionMinima{tipo: NotaMinima, notaMinima: nota(12)}, ErrNotaMinimaInvalida},
		"nota mínima negativa":       {CondicionMinima{tipo: NotaMinima, notaMinima: nota(-1)}, ErrNotaMinimaInvalida},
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

func TestNewvaluacionOptativaCondicionSobreParteInexistente(t *testing.T) {
	porcentajes := map[TipoEvaluacion]float64{Teoria: 100}
	condiciones := map[TipoEvaluacion]CondicionMinima{Practicas: {tipo: AprobarParte}}

	_, err := NewEvaluacionOptativa(porcentajes, condiciones)

	if !errors.Is(err, ErrCondicionSobreParteInexistente) {
		t.Errorf("se esperaba ErrCondicionSobreParteInexistente, se obtuvo %v", err)
	}
}
