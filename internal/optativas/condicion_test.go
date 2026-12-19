package optativas

import (
	"reflect"
	"testing"
)

func TestNewCondicionMinima(t *testing.T) {
	casos := map[string]struct {
		condicion CondicionMinima
		existe    bool
	}{
		"Es necesario que la nota de teoría y la de prácticas sea igual o superior a 4": {CondicionMinima{tipo: NotaMinima, partes: []TipoEvaluacion{Teoria, Practicas}}, true},
		"Hay que superar unos mínimos en prácticas":                                     {CondicionMinima{tipo: AprobarParte, partes: []TipoEvaluacion{Practicas}}, true},
		"Hay que sacar al menos un 4 en e1":                                             {CondicionMinima{tipo: NotaMinima, partes: []TipoEvaluacion{Practicas}}, true},
		"No se exigen mínimos en teoría":                                                {CondicionMinima{}, false},
		"La teoría vale un 40 % de la nota":                                             {CondicionMinima{}, false},
	}

	for frase, esperado := range casos {
		t.Run(frase, func(t *testing.T) {
			t.Parallel()
			condicion, existe := newCondicionMinima(frase, map[string]TipoEvaluacion{"e1": Practicas})

			if existe != esperado.existe || !reflect.DeepEqual(condicion, esperado.condicion) {
				t.Errorf("newCondicionMinima() = %v, %v, se esperaba %v, %v", condicion, existe, esperado.condicion, esperado.existe)
			}
		})
	}
}
