package optativas

import (
	"errors"
	"maps"
	"testing"
)

func incorporar(t *testing.T, oferta *OfertaOptativas, codigo CodigoAsignatura, porcentajes map[TipoEvaluacion]float64, partesConCondicion ...TipoEvaluacion) {
	t.Helper()
	if err := oferta.IncorporarEvaluacion(codigo, porcentajes, partesConCondicion...); err != nil {
		t.Fatalf("no se esperaba un error al incorporar %s: %v", codigo, err)
	}
}

func TestIncorporarEvaluacionRepetida(t *testing.T) {
	oferta := NewOfertaOptativas("2025-2026")
	incorporar(t, oferta, "00000AA", map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60})

	err := oferta.IncorporarEvaluacion("00000AA", map[TipoEvaluacion]float64{Teoria: 70, Practicas: 30})

	if !errors.Is(err, ErrOptativaRepetida) {
		t.Errorf("IncorporarEvaluacion() = %v, se esperaba %v", err, ErrOptativaRepetida)
	}
	if obtenido := oferta.OptativasDeContinua()["00000AA"]; obtenido != SoloContinua {
		t.Errorf("la evaluación incorporada primero ha cambiado a %v, se esperaba %v", obtenido, SoloContinua)
	}
}

func TestIncorporarEvaluacionInvalida(t *testing.T) {
	oferta := NewOfertaOptativas("2025-2026")

	err := oferta.IncorporarEvaluacion("00000AA", map[TipoEvaluacion]float64{Teoria: 50, Practicas: 30})

	if esperado := (PorcentajesNoSuman100Error{Suma: 80}); !errors.Is(err, esperado) {
		t.Errorf("IncorporarEvaluacion() = %v, se esperaba %v", err, esperado)
	}
	if obtenido := oferta.OptativasDeContinua(); len(obtenido) != 0 {
		t.Errorf("OptativasDeContinua() = %v, no se esperaba ninguna optativa", obtenido)
	}
}

func TestOptativasDeContinua(t *testing.T) {
	oferta := NewOfertaOptativas("2025-2026")
	incorporar(t, oferta, "00000AA", map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60})
	incorporar(t, oferta, "00000AB", map[TipoEvaluacion]float64{Teoria: 40, Practicas: 60}, Teoria)
	incorporar(t, oferta, "00000AC", map[TipoEvaluacion]float64{Teoria: 70, Practicas: 30})
	esperado := map[CodigoAsignatura]ResultadoContinua{
		"00000AA": SoloContinua,
		"00000AB": ContinuaConCondicionMinima,
	}

	if obtenido := oferta.OptativasDeContinua(); !maps.Equal(obtenido, esperado) {
		t.Errorf("OptativasDeContinua() = %v, se esperaba %v", obtenido, esperado)
	}
}

func TestOptativasDeContinuaGuiasReales(t *testing.T) {
	oferta := NewOfertaOptativas("2025-2026")
	incorporar(t, oferta, "29611FC", map[TipoEvaluacion]float64{Teoria: 30, Practicas: 60, Participacion: 10})
	incorporar(t, oferta, "29611AB", map[TipoEvaluacion]float64{Teoria: 45, Practicas: 45, Participacion: 10}, Teoria, Practicas)
	esperado := map[CodigoAsignatura]ResultadoContinua{
		"29611FC": SoloContinua,
		"29611AB": ContinuaConCondicionMinima,
	}

	if obtenido := oferta.OptativasDeContinua(); !maps.Equal(obtenido, esperado) {
		t.Errorf("OptativasDeContinua() = %v, se esperaba %v", obtenido, esperado)
	}
}
