package optativas

import (
	"fmt"
	"maps"
)

type CodigoAsignatura string

type OfertaOptativas struct {
	cursoAcademico string
	evaluaciones   map[CodigoAsignatura]EvaluacionOptativa
}

func NewOfertaOptativas(cursoAcademico string, guiasPorCodigo map[CodigoAsignatura]string) (OfertaOptativas, error) {
	evaluaciones := make(map[CodigoAsignatura]EvaluacionOptativa, len(guiasPorCodigo))
	for codigo, guia := range guiasPorCodigo {
		evaluacion, err := evaluacionDeLaGuia(guia)
		if err != nil {
			return OfertaOptativas{}, fmt.Errorf("guía de %s: %w", codigo, err)
		}
		evaluaciones[codigo] = evaluacion
	}
	return OfertaOptativas{cursoAcademico: cursoAcademico, evaluaciones: evaluaciones}, nil
}

func (o OfertaOptativas) OptativasDeContinua() map[CodigoAsignatura]ResultadoContinua {
	resultados := make(map[CodigoAsignatura]ResultadoContinua, len(o.evaluaciones))
	for codigo, evaluacion := range o.evaluaciones {
		resultados[codigo] = evaluacion.resultadoContinua()
	}

	maps.DeleteFunc(resultados, func(_ CodigoAsignatura, resultado ResultadoContinua) bool {
		return resultado == NoEsContinua
	})

	return resultados
}
