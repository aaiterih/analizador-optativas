package optativas

import (
	"maps"
	"slices"
	"testing"
)

func TestEvaluacionOrdinaria(t *testing.T) {
	ordinaria := newEvaluacionOrdinaria("Evaluación ordinaria<td><p>Teoría</p></td><td><p>40%</p></td><td><p>Prácticas</p></td><td><p>60%</p></td><p>Hay que sacar un 4 en teoría. Sin mínimos en prácticas.</p>Evaluación extraordinaria<td><p>Teoría</p></td><td><p>100%</p></td><p>Examen final.</p>")

	porcentajes, err := ordinaria.porcentajes()
	if esperado := map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}; err != nil || !maps.Equal(porcentajes, esperado) {
		t.Errorf("porcentajes() = %v, %v, se esperaba %v", porcentajes, err, esperado)
	}
	if esperado := []string{"hay que sacar un 4 en teoría", "sin mínimos en prácticas."}; !slices.Equal(ordinaria.frases(), esperado) {
		t.Errorf("frases() = %q, se esperaba %q", ordinaria.frases(), esperado)
	}
}
