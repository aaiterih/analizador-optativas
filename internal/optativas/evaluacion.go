package optativas

import "slices"

type TipoEvaluacion string

const (
	Teoria        TipoEvaluacion = "teoria"
	Practicas     TipoEvaluacion = "practicas"
	Trabajos      TipoEvaluacion = "trabajos"
	Entregables   TipoEvaluacion = "entregables"
	Participacion TipoEvaluacion = "participacion"
)

func (t TipoEvaluacion) esContinua() bool {
	return slices.Contains([]TipoEvaluacion{Practicas, Trabajos, Entregables, Participacion}, t)
}
