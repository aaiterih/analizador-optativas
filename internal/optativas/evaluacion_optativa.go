package optativas

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
)

const (
	umbralEvaluacionContinua = 50.0
	toleranciaSuma           = 1e-9
)

type PorcentajeFueraDeRangoError struct {
	Parte      TipoEvaluacion
	Porcentaje float64
}

func (e PorcentajeFueraDeRangoError) Error() string {
	return fmt.Sprintf("%s pesa un %v %%, fuera del rango de 0 a 100", e.Parte, e.Porcentaje)
}

type PorcentajesNoSuman100Error struct {
	Suma float64
}

func (e PorcentajesNoSuman100Error) Error() string {
	return fmt.Sprintf("los porcentajes suman %v y tienen que sumar 100", e.Suma)
}

type CondicionSobreParteInexistenteError struct {
	Parte TipoEvaluacion
}

func (e CondicionSobreParteInexistenteError) Error() string {
	return fmt.Sprintf("hay una condición sobre %s, que no está en la evaluación", e.Parte)
}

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
	var errores []error
	for parte, porcentaje := range e.porcentajes {
		if porcentaje < 0 || porcentaje > 100 {
			errores = append(errores, PorcentajeFueraDeRangoError{Parte: parte, Porcentaje: porcentaje})
		}
	}
	if suma := e.porcentajeDe(cualquierParte); math.Abs(suma-100) > toleranciaSuma {
		errores = append(errores, PorcentajesNoSuman100Error{Suma: suma})
	}
	for _, parte := range e.partesConCondicion {
		if _, existe := e.porcentajes[parte]; !existe {
			errores = append(errores, CondicionSobreParteInexistenteError{Parte: parte})
		}
	}
	return errors.Join(errores...)
}

func cualquierParte(TipoEvaluacion) bool {
	return true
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
