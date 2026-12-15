package optativas

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	filaDePonderacion = regexp.MustCompile(`<td>\s*<p>([^<]+)</p>\s*</td>\s*<td>\s*<p>([\d.]+)%</p>`)
	parrafo           = regexp.MustCompile(`<(?:p|li)>([^<]*)</(?:p|li)>`)
	apartado          = regexp.MustCompile(`^(e\d+)\.\s`)
	nombreDeApartado  = regexp.MustCompile(`\be\d+\b`)
	negacion          = regexp.MustCompile(`\b(no se exigen?|sin)\b`)
)

var formasDeNotaMinima = []*regexp.Regexp{
	regexp.MustCompile(`al menos,? (un |una )?(\d|la mitad)`),
	regexp.MustCompile(`(mayor|superior)(es)? o igual(es)? (a|que) \d`),
	regexp.MustCompile(`igual(es)? o (mayor|superior)(es)? (a|que|de) \d`),
	regexp.MustCompile(`mínimo exigido|nota mínima|calificación mínima`),
}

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
	return newEvaluacionOptativa(porcentajes, condicionesMinimas(ordinaria, porcentajes))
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

func condicionesMinimas(ordinaria string, porcentajes map[TipoEvaluacion]float64) map[TipoEvaluacion]CondicionMinima {
	parrafos := parrafosDe(ordinaria)
	apartados := apartadosNombrados(parrafos)
	condiciones := make(map[TipoEvaluacion]CondicionMinima)
	for _, frase := range frasesDe(parrafos) {
		tipo, hayCondicion := condicionDeLaFrase(frase)
		if !hayCondicion {
			continue
		}
		for _, parte := range partesDeLaFrase(frase, apartados, porcentajes) {
			condiciones[parte] = CondicionMinima{tipo: tipo}
		}
	}
	return condiciones
}

func parrafosDe(ordinaria string) []string {
	var parrafos []string
	for _, p := range parrafo.FindAllStringSubmatch(strings.ToLower(ordinaria), -1) {
		parrafos = append(parrafos, p[1])
	}
	return parrafos
}

func frasesDe(parrafos []string) []string {
	var frases []string
	for _, texto := range parrafos {
		frases = append(frases, strings.Split(texto, ". ")...)
	}
	return frases
}

func apartadosNombrados(parrafos []string) map[string]TipoEvaluacion {
	apartados := make(map[string]TipoEvaluacion)
	for _, texto := range parrafos {
		nombre := apartado.FindStringSubmatch(texto)
		parte, existe := parteNombrada(texto)
		if nombre != nil && existe {
			apartados[nombre[1]] = parte
		}
	}
	return apartados
}

func condicionDeLaFrase(frase string) (TipoCondicion, bool) {
	if antes, _, hayMinimos := strings.Cut(frase, "mínimos"); hayMinimos {
		return AprobarParte, !negacion.MatchString(antes)
	}
	for _, forma := range formasDeNotaMinima {
		if donde := forma.FindStringIndex(frase); donde != nil {
			return NotaMinima, !negacion.MatchString(frase[:donde[0]])
		}
	}
	return "", false
}

func partesDeLaFrase(frase string, apartados map[string]TipoEvaluacion, porcentajes map[TipoEvaluacion]float64) []TipoEvaluacion {
	var partes []TipoEvaluacion
	for _, p := range partesPorPalabra {
		if strings.Contains(frase, p.palabra) {
			partes = append(partes, p.parte)
		}
	}
	for _, nombre := range nombreDeApartado.FindAllString(frase, -1) {
		if parte, existe := apartados[nombre]; existe {
			partes = append(partes, parte)
		}
	}
	return slices.DeleteFunc(partes, func(parte TipoEvaluacion) bool {
		_, ponderada := porcentajes[parte]
		return !ponderada
	})
}
