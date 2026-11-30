package optativas

import "maps"

type CodigoAsignatura string

type OfertaOptativas struct {
	cursoAcademico string
	evaluaciones   map[CodigoAsignatura]EvaluacionOptativa
}

func NewOfertaOptativas(cursoAcademico string, evaluaciones map[CodigoAsignatura]EvaluacionOptativa) OfertaOptativas {
	return OfertaOptativas{cursoAcademico: cursoAcademico, evaluaciones: maps.Clone(evaluaciones)}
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
