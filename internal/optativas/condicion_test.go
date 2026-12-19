package optativas

import (
	"slices"
	"testing"
)

func TestNewCondicionMinima(t *testing.T) {
	casos := map[string]struct {
		condicion CondicionMinima
		existe    bool
	}{
		"Es necesario que la nota de teoría y la de prácticas sea igual o superior a 4": {CondicionMinima{Teoria, Practicas}, true},
		"Hay que superar unos mínimos en prácticas":                                     {CondicionMinima{Practicas}, true},
		"Hay que sacar al menos un 4 en e1":                                             {CondicionMinima{Practicas}, true},
		"La nota de teoría debe ser mayor o igual a 4":                                  {CondicionMinima{Teoria}, true},
		"Se exige una nota mínima de 4 en teoría":                                       {CondicionMinima{Teoria}, true},
		"Sin mínimos en teoría":                                                         {nil, false},
		"No se exige nota mínima en teoría":                                             {nil, false},
		"No se exigen mínimos en teoría":                                                {nil, false},
		"La teoría vale un 40 % de la nota":                                             {nil, false},
	}

	for frase, esperado := range casos {
		t.Run(frase, func(t *testing.T) {
			t.Parallel()
			condicion, existe := newCondicionMinima(frase, map[string]TipoEvaluacion{"e1": Practicas})

			if existe != esperado.existe || !slices.Equal(condicion, esperado.condicion) {
				t.Errorf("newCondicionMinima() = %v, %v, se esperaba %v, %v", condicion, existe, esperado.condicion, esperado.existe)
			}
		})
	}
}
