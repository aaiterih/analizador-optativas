package optativas

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	filaDePonderacion = regexp.MustCompile(`<td>\s*<p>([^<]+)</p>\s*</td>\s*<td>\s*<p>([\d.]+)%</p>`)
	parrafo           = regexp.MustCompile(`<(?:p|li)>([^<]*)</(?:p|li)>`)
	celda             = regexp.MustCompile(`(?s)<td>.*?</td>`)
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

type ActividadDesconocidaError struct {
	Actividad string
}

func (e ActividadDesconocidaError) Error() string {
	return fmt.Sprintf("no se sabe qué parte de la evaluación es %q", e.Actividad)
}

type evaluacionOrdinaria string

func newEvaluacionOrdinaria(guia string) evaluacionOrdinaria {
	_, ordinaria, _ := strings.Cut(strings.ReplaceAll(guia, "&#13;", ""), "Evaluación ordinaria")
	ordinaria, _, _ = strings.Cut(ordinaria, "Evaluación extraordinaria")
	return evaluacionOrdinaria(ordinaria)
}

func (o evaluacionOrdinaria) porcentajes() (map[TipoEvaluacion]float64, error) {
	porcentajes := make(map[TipoEvaluacion]float64)
	for _, fila := range filaDePonderacion.FindAllStringSubmatch(string(o), -1) {
		partes := partesNombradasEn(fila[1])
		if len(partes) == 0 {
			return nil, ActividadDesconocidaError{Actividad: fila[1]}
		}
		porcentaje, err := strconv.ParseFloat(fila[2], 64)
		if err != nil {
			return nil, err
		}
		porcentajes[partes[0]] += porcentaje
	}
	return porcentajes, nil
}

func (o evaluacionOrdinaria) parrafos() []string {
	var parrafos []string
	for _, p := range parrafo.FindAllStringSubmatch(strings.ToLower(celda.ReplaceAllString(string(o), "")), -1) {
		parrafos = append(parrafos, p[1])
	}
	return parrafos
}

func (o evaluacionOrdinaria) frases() []string {
	var frases []string
	for _, texto := range o.parrafos() {
		frases = append(frases, strings.Split(texto, ". ")...)
	}
	return frases
}

func (o evaluacionOrdinaria) apartados() map[string]TipoEvaluacion {
	apartados := make(map[string]TipoEvaluacion)
	for _, texto := range o.parrafos() {
		nombre := apartado.FindStringSubmatch(texto)
		partes := partesNombradasEn(texto)
		if nombre != nil && len(partes) > 0 {
			apartados[nombre[1]] = partes[0]
		}
	}
	return apartados
}

func evaluacionDeLaGuia(guia string) (EvaluacionOptativa, error) {
	ordinaria := newEvaluacionOrdinaria(guia)
	porcentajes, err := ordinaria.porcentajes()
	if err != nil {
		return EvaluacionOptativa{}, err
	}
	return newEvaluacionOptativa(porcentajes, condicionesMinimas(ordinaria.frases(), ordinaria.apartados()))
}

func condicionesMinimas(frases []string, apartados map[string]TipoEvaluacion) map[TipoEvaluacion]CondicionMinima {
	condiciones := make(map[TipoEvaluacion]CondicionMinima)
	for _, frase := range frases {
		tipo, hayCondicion := condicionDeLaFrase(frase)
		if !hayCondicion {
			continue
		}
		for _, parte := range partesDeLaFrase(frase, apartados) {
			condiciones[parte] = CondicionMinima{tipo: tipo}
		}
	}
	return condiciones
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

func partesDeLaFrase(frase string, apartados map[string]TipoEvaluacion) []TipoEvaluacion {
	partes := partesNombradasEn(frase)
	for _, nombre := range nombreDeApartado.FindAllString(frase, -1) {
		if parte, existe := apartados[nombre]; existe {
			partes = append(partes, parte)
		}
	}
	return partes
}
