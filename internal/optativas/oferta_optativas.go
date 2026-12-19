package optativas

import (
	"cmp"
	"fmt"
	"slices"
)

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

type OptativaDeContinua struct {
	Codigo        CodigoAsignatura
	PesoContinua  float64
	ConNotaMinima bool
}

func (o OfertaOptativas) OptativasDeContinua(entreLasQueDudo []CodigoAsignatura) ([]OptativaDeContinua, error) {
	var deContinua []OptativaDeContinua
	for _, codigo := range entreLasQueDudo {
		evaluacion, existe := o.evaluaciones[codigo]
		if !existe {
			return nil, OptativaNoOfertadaError{Codigo: codigo}
		}
		if evaluacion.seApruebaPorContinua() {
			deContinua = append(deContinua, OptativaDeContinua{
				Codigo:        codigo,
				PesoContinua:  evaluacion.porcentajeContinua(),
				ConNotaMinima: evaluacion.exigeNotaMinima(),
			})
		}
	}
	slices.SortFunc(deContinua, OptativaDeContinua.deMasAMenosContinua)
	return deContinua, nil
}

func (o OptativaDeContinua) deMasAMenosContinua(otra OptativaDeContinua) int {
	return cmp.Or(
		cmp.Compare(otra.PesoContinua, o.PesoContinua),
		cmp.Compare(o.Codigo, otra.Codigo),
	)
}
