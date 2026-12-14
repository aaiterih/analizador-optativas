package optativas

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	filaDePonderacion = regexp.MustCompile(`<td>\s*<p>([^<]+)</p>\s*</td>\s*<td>\s*<p>([\d.]+)%</p>`)
	parrafoConMinimos = regexp.MustCompile(`<p>([^<]*mínimos[^<]*)</p>`)
	negacion          = regexp.MustCompile(`\b(no|sin)\b`)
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

type ActividadDesconocidaError struct {
	Actividad string
}

func (e ActividadDesconocidaError) Error() string {
	return fmt.Sprintf("no se sabe qué parte de la evaluación es %q", e.Actividad)
}

func evaluacionDeLaGuia(guia string) (EvaluacionOptativa, error) {
	ordinaria := evaluacionOrdinaria(guia)
	porcentajes := make(map[TipoEvaluacion]float64)
	for _, fila := range filaDePonderacion.FindAllStringSubmatch(ordinaria, -1) {
		parte, existe := parteNombrada(fila[1])
		if !existe {
			return EvaluacionOptativa{}, ActividadDesconocidaError{Actividad: fila[1]}
		}
		porcentaje, err := strconv.ParseFloat(fila[2], 64)
		if err != nil {
			return EvaluacionOptativa{}, err
		}
		porcentajes[parte] += porcentaje
	}
	return newEvaluacionOptativa(porcentajes, condicionesMinimas(ordinaria))
}

func evaluacionOrdinaria(guia string) string {
	_, ordinaria, _ := strings.Cut(strings.ReplaceAll(guia, "&#13;", ""), "Evaluación ordinaria")
	ordinaria, _, _ = strings.Cut(ordinaria, "Evaluación extraordinaria")
	return ordinaria
}

func parteNombrada(actividad string) (TipoEvaluacion, bool) {
	actividad = strings.ToLower(actividad)
	for _, p := range partesPorPalabra {
		if strings.Contains(actividad, p.palabra) {
			return p.parte, true
		}
	}
	return "", false
}

func condicionesMinimas(ordinaria string) map[TipoEvaluacion]CondicionMinima {
	condiciones := make(map[TipoEvaluacion]CondicionMinima)
	for _, parrafo := range parrafoConMinimos.FindAllStringSubmatch(ordinaria, -1) {
		for _, frase := range strings.Split(strings.ToLower(parrafo[1]), ".") {
			antes, _, hayMinimos := strings.Cut(frase, "mínimos")
			if !hayMinimos || negacion.MatchString(antes) {
				continue
			}
			for _, p := range partesPorPalabra {
				if strings.Contains(frase, p.palabra) {
					condiciones[p.parte] = CondicionMinima{tipo: AprobarParte}
				}
			}
		}
	}
	return condiciones
}
