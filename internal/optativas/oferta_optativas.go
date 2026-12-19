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

type OptativaNoOfertadaError struct {
	Codigo CodigoAsignatura
}

func (e OptativaNoOfertadaError) Error() string {
	return fmt.Sprintf("%s no está en la oferta de optativas", e.Codigo)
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

func (o OfertaOptativas) EvaluacionContinuaDe(codigo CodigoAsignatura) (ResultadoContinua, error) {
	evaluacion, existe := o.evaluaciones[codigo]
	if !existe {
		return "", OptativaNoOfertadaError{Codigo: codigo}
	}
	return evaluacion.resultadoContinua(), nil
}
