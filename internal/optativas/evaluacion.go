package optativas

import (
	"slices"
	"strings"
)

type TipoEvaluacion string

const (
	Teoria        TipoEvaluacion = "teoria"
	Practicas     TipoEvaluacion = "practicas"
	Trabajos      TipoEvaluacion = "trabajos"
	Entregables   TipoEvaluacion = "entregables"
	Participacion TipoEvaluacion = "participacion"
)

var partesPorPalabra = []struct {
	palabra string
	parte   TipoEvaluacion
}{
	{"teor", Teoria},
	{"teór", Teoria},
	{"práctic", Practicas},
	{"participación", Participacion},
	{"seminario", Participacion},
	{"trabajo", Trabajos},
	{"entregable", Entregables},
}

func partesNombradasEn(texto string) []TipoEvaluacion {
	texto = strings.ToLower(texto)
	var partes []TipoEvaluacion
	for _, p := range partesPorPalabra {
		if strings.Contains(texto, p.palabra) && !slices.Contains(partes, p.parte) {
			partes = append(partes, p.parte)
		}
	}
	return partes
}

func (t TipoEvaluacion) esContinua() bool {
	return slices.Contains([]TipoEvaluacion{Practicas, Trabajos, Entregables, Participacion}, t)
}
