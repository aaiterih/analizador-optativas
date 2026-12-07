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

func NewEvaluacionOptativa(porcentajes map[TipoEvaluacion]float64, partesConCondicion ...TipoEvaluacion) (EvaluacionOptativa, error) {
	err := errors.Join(
		validarPorcentajes(porcentajes),
		errorSi(slices.ContainsFunc(partesConCondicion, func(parte TipoEvaluacion) bool {
			_, existe := porcentajes[parte]
			return !existe
		}), ErrCondicionSobreParteInexistente),
	)
	if err != nil {
		return EvaluacionOptativa{}, err
	}

	return EvaluacionOptativa{porcentajes: maps.Clone(porcentajes), partesConCondicion: slices.Clone(partesConCondicion)}, nil
}

func validarPorcentajes(porcentajes map[TipoEvaluacion]float64) error {
	valores := slices.Collect(maps.Values(porcentajes))

	return errors.Join(
		errorSi(slices.ContainsFunc(valores, fueraDeRango), ErrPorcentajeFueraDeRango),
		errorSi(!sumaCien(valores), ErrPorcentajesNoSuman100),
	)
}

func fueraDeRango(porcentaje float64) bool {
	return porcentaje < 0 || porcentaje > 100
}

func sumaCien(valores []float64) bool {
	return math.Abs(suma(valores)-100) < toleranciaSuma
}

func suma(valores []float64) float64 {
	total := 0.0
	for _, valor := range valores {
		total += valor
	}
	return total
}

func errorSi(condicion bool, err error) error {
	if condicion {
		return err
	}
	return nil
}

func (e EvaluacionOptativa) superaUmbralContinua() bool {
	return e.porcentajeContinua() > umbralEvaluacionContinua
}

func (e EvaluacionOptativa) porcentajeContinua() float64 {
	total := 0.0
	for tipo, porcentaje := range e.porcentajes {
		if tipo.esContinua() {
			total += porcentaje
		}
	}
	return total
}

func (e EvaluacionOptativa) tieneCondicionMinima() bool {
	return len(e.partesConCondicion) > 0
}

func (e EvaluacionOptativa) resultadoContinua() ResultadoContinua {
	switch {
	case !e.superaUmbralContinua():
		return NoEsContinua
	case e.tieneCondicionMinima():
		return ContinuaConCondicionMinima
	default:
		return SoloContinua
	}
}
