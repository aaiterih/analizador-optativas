package optativas

import (
	"errors"
	"maps"
)

var ErrOptativaRepetida = errors.New("la oferta ya tiene una evaluación para esa optativa")

type CodigoAsignatura string

type OfertaOptativas struct {
	cursoAcademico string
	evaluaciones   map[CodigoAsignatura]EvaluacionOptativa
}

func NewOfertaOptativas(cursoAcademico string) *OfertaOptativas {
	return &OfertaOptativas{cursoAcademico: cursoAcademico, evaluaciones: make(map[CodigoAsignatura]EvaluacionOptativa)}
}

func (o *OfertaOptativas) IncorporarEvaluacion(codigo CodigoAsignatura, porcentajes map[TipoEvaluacion]float64, partesConCondicion ...TipoEvaluacion) error {
	if _, existe := o.evaluaciones[codigo]; existe {
		return ErrOptativaRepetida
	}
	evaluacion, err := newEvaluacionOptativa(porcentajes, partesConCondicion...)
	if err != nil {
		return err
	}
	o.evaluaciones[codigo] = evaluacion
	return nil
}

func (o *OfertaOptativas) OptativasDeContinua() map[CodigoAsignatura]ResultadoContinua {
	resultados := make(map[CodigoAsignatura]ResultadoContinua, len(o.evaluaciones))
	for codigo, evaluacion := range o.evaluaciones {
		resultados[codigo] = evaluacion.resultadoContinua()
	}

	maps.DeleteFunc(resultados, func(_ CodigoAsignatura, resultado ResultadoContinua) bool {
		return resultado == NoEsContinua
	})

	return resultados
}
