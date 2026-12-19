package optativas

import (
	"errors"
	"fmt"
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
	porcentajes map[TipoEvaluacion]float64
	condiciones []CondicionMinima
}

func newEvaluacionOptativa(porcentajes map[TipoEvaluacion]float64, condiciones []CondicionMinima) (EvaluacionOptativa, error) {
	evaluacion := EvaluacionOptativa{porcentajes: porcentajes, condiciones: condiciones}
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
	if suma := e.suma(); math.Abs(suma-100) > toleranciaSuma {
		errores = append(errores, PorcentajesNoSuman100Error{Suma: suma})
	}
	for _, condicion := range e.condiciones {
		for _, parte := range condicion {
			if _, existe := e.porcentajes[parte]; !existe {
				errores = append(errores, CondicionSobreParteInexistenteError{Parte: parte})
			}
		}
	}
	return errors.Join(errores...)
}

func (e EvaluacionOptativa) suma() float64 {
	total := 0.0
	for _, porcentaje := range e.porcentajes {
		total += porcentaje
	}
	return total
}

func (e EvaluacionOptativa) porcentajeContinua() float64 {
	total := 0.0
	for parte, porcentaje := range e.porcentajes {
		if parte.esContinua() {
			total += porcentaje
		}
	}
	return total
}

type ResultadoContinua string

const (
	NoEsContinua               ResultadoContinua = "no_es_continua"
	ContinuaConCondicionMinima ResultadoContinua = "continua_con_condicion_minima"
	SoloContinua               ResultadoContinua = "solo_continua"
)

func (e EvaluacionOptativa) resultadoContinua() ResultadoContinua {
	switch {
	case e.porcentajeContinua() <= umbralEvaluacionContinua:
		return NoEsContinua
	case slices.ContainsFunc(e.condiciones, CondicionMinima.exigeFueraDeLaContinua):
		return ContinuaConCondicionMinima
	default:
		return SoloContinua
	}
}
