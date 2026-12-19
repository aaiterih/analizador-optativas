package optativas

import (
	"slices"
	"testing"
)

func TestPartesNombradasEn(t *testing.T) {
	casos := map[string][]TipoEvaluacion{
		"Prácticas de laboratorio":                      {Practicas},
		"tanto la parte teórica como la parte práctica": {Teoria, Practicas},
		"Examen oral": nil,
	}

	for texto, esperado := range casos {
		t.Run(texto, func(t *testing.T) {
			t.Parallel()
			if obtenido := partesNombradasEn(texto); !slices.Equal(obtenido, esperado) {
				t.Errorf("partesNombradasEn() = %v, se esperaba %v", obtenido, esperado)
			}
		})
	}
}
