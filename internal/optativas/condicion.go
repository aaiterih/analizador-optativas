package optativas

import (
	"errors"
	"maps"
	"slices"
)

type TipoCondicion string

const (
	NotaMinima   TipoCondicion = "nota_minima"
	AprobarParte TipoCondicion = "aprobar_parte"
)

var (
	ErrNotaMinimaInvalida             = errors.New("una nota mínima tiene que tener una nota entre 0 y 10")
	ErrCondicionSobreParteInexistente = errors.New("hay una condición sobre una parte que no está en la evaluación")
	ErrAprobarParteConNota            = errors.New("una condición de aprobar una parte no puede tener nota")
)

type CondicionMinima struct {
	tipo       TipoCondicion
	notaMinima *float64
}

func NewCondicionNotaMinima(nota float64) (CondicionMinima, error) {
	if !notaEnRango(&nota) {
		return CondicionMinima{}, ErrNotaMinimaInvalida
	}

	return CondicionMinima{tipo: NotaMinima, notaMinima: &nota}, nil
}

func NewCondicionAprobarParte() CondicionMinima {
	return CondicionMinima{tipo: AprobarParte}
}

func validarCondiciones(porcentajes map[TipoEvaluacion]float64, condiciones map[TipoEvaluacion]CondicionMinima) error {
	valores := slices.Collect(maps.Values(condiciones))

	return errors.Join(
		errorSi(slices.ContainsFunc(valores, CondicionMinima.notaMinimaInvalida), ErrNotaMinimaInvalida),
		errorSi(slices.ContainsFunc(valores, CondicionMinima.aprobarParteConNota), ErrAprobarParteConNota),
		errorSi(tieneParteInexistente(porcentajes, condiciones), ErrCondicionSobreParteInexistente),
	)
}

func tieneParteInexistente(porcentajes map[TipoEvaluacion]float64, condiciones map[TipoEvaluacion]CondicionMinima) bool {
	return slices.ContainsFunc(slices.Collect(maps.Keys(condiciones)), func(tipo TipoEvaluacion) bool {
		_, existe := porcentajes[tipo]
		return !existe
	})
}

func (c CondicionMinima) notaMinimaInvalida() bool {
	return c.tipo == NotaMinima && !notaEnRango(c.notaMinima)
}

func (c CondicionMinima) aprobarParteConNota() bool {
	return c.tipo == AprobarParte && c.notaMinima != nil
}

func notaEnRango(nota *float64) bool {
	return nota != nil && *nota >= 0 && *nota <= 10
}
