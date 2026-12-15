package optativas

import "fmt"

type CodigoAsignatura string

type GuiaInvalidaError struct {
	Codigo CodigoAsignatura
	Err    error
}

func (e GuiaInvalidaError) Error() string {
	return fmt.Sprintf("guía de %s: %v", e.Codigo, e.Err)
}

func (e GuiaInvalidaError) Unwrap() error {
	return e.Err
}

type OfertaOptativas struct {
	evaluaciones map[CodigoAsignatura]EvaluacionOptativa
}

func NewOfertaOptativas(guiasPorCodigo map[CodigoAsignatura]string) (OfertaOptativas, error) {
	evaluaciones := make(map[CodigoAsignatura]EvaluacionOptativa, len(guiasPorCodigo))
	for codigo, guia := range guiasPorCodigo {
		evaluacion, err := evaluacionDeLaGuia(guia)
		if err != nil {
			return OfertaOptativas{}, GuiaInvalidaError{Codigo: codigo, Err: err}
		}
		evaluaciones[codigo] = evaluacion
	}
	return OfertaOptativas{evaluaciones: evaluaciones}, nil
}

func (o OfertaOptativas) OptativasDeContinua() map[CodigoAsignatura]ResultadoContinua {
	resultados := make(map[CodigoAsignatura]ResultadoContinua, len(o.evaluaciones))
	for codigo, evaluacion := range o.evaluaciones {
		if resultado := evaluacion.resultadoContinua(); resultado != NoEsContinua {
			resultados[codigo] = resultado
		}
	}
	return resultados
}
