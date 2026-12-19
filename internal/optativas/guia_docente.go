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
)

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
	var condiciones []CondicionMinima
	apartados := ordinaria.apartados()
	for _, frase := range ordinaria.frases() {
		if condicion, existe := newCondicionMinima(frase, apartados); existe {
			condiciones = append(condiciones, condicion)
		}
	}
	return newEvaluacionOptativa(porcentajes, condiciones)
}
