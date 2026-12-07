package optativas

import (
	"errors"
	"maps"
	"math"
	"slices"
)

const (
	umbralEvaluacionContinua = 50.0
	toleranciaSuma           = 1e-9
)

var (
	ErrPorcentajeFueraDeRango         = errors.New("hay un porcentaje fuera del rango de 0 a 100")
	ErrPorcentajesNoSuman100          = errors.New("los porcentajes no suman 100")
	ErrCondicionSobreParteInexistente = errors.New("hay una condición sobre una parte que no está en la evaluación")
)

type EvaluacionOptativa struct {
	porcentajes        map[TipoEvaluacion]float64
	partesConCondicion []TipoEvaluacion
}

func newEvaluacionOptativa(porcentajes map[TipoEvaluacion]float64, partesConCondicion ...TipoEvaluacion) (EvaluacionOptativa, error) {
	evaluacion := EvaluacionOptativa{porcentajes: maps.Clone(porcentajes), partesConCondicion: slices.Clone(partesConCondicion)}
	if err := evaluacion.validar(); err != nil {
		return EvaluacionOptativa{}, err
	}
	return evaluacion, nil
}

func (e EvaluacionOptativa) validar() error {
	return errors.Join(
		errorSi(slices.ContainsFunc(slices.Collect(maps.Values(e.porcentajes)), fueraDeRango), ErrPorcentajeFueraDeRango),
		errorSi(math.Abs(e.porcentajeDe(cualquierParte)-100) > toleranciaSuma, ErrPorcentajesNoSuman100),
		errorSi(slices.ContainsFunc(e.partesConCondicion, e.noTiene), ErrCondicionSobreParteInexistente),
	)
}

func fueraDeRango(porcentaje float64) bool {
	return porcentaje < 0 || porcentaje > 100
}

func cualquierParte(TipoEvaluacion) bool {
	return true
}

func (e EvaluacionOptativa) noTiene(parte TipoEvaluacion) bool {
	_, existe := e.porcentajes[parte]
	return !existe
}

func errorSi(condicion bool, err error) error {
	if condicion {
		return err
	}
	return nil
}

func (e EvaluacionOptativa) porcentajeDe(cuenta func(TipoEvaluacion) bool) float64 {
	total := 0.0
	for parte, porcentaje := range e.porcentajes {
		if cuenta(parte) {
			total += porcentaje
		}
	}
	return total
}

func (e EvaluacionOptativa) superaUmbralContinua() bool {
	return e.porcentajeDe(TipoEvaluacion.esContinua) > umbralEvaluacionContinua
}

func (e EvaluacionOptativa) resultadoContinua() ResultadoContinua {
	switch {
	case !e.superaUmbralContinua():
		return NoEsContinua
	case len(e.partesConCondicion) > 0:
		return ContinuaConCondicionMinima
	default:
		return SoloContinua
	}
}
