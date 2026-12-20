package optativas

import (
	"regexp"
	"slices"
)

var (
	nombreDeApartado = regexp.MustCompile(`\be\d+\b`)
	negacion         = regexp.MustCompile(`\b(no se exigen?|sin)\b`)
)

var formasDeNotaMinima = []*regexp.Regexp{
	regexp.MustCompile(`mínimos`),
	regexp.MustCompile(`al menos,? (un )?(\d|la mitad)`),
	regexp.MustCompile(`mayor o igual a \d`),
	regexp.MustCompile(`igual o superior a \d`),
	regexp.MustCompile(`mínimo exigido|nota mínima`),
	regexp.MustCompile(`aprobar (tanto |ambas )?(la )?(parte|teor|práctic)`),
}

type CondicionMinima []TipoEvaluacion

func newCondicionMinima(frase string, apartados map[string]TipoEvaluacion) (CondicionMinima, bool) {
	if !pideUnMinimo(frase) {
		return nil, false
	}
	partes := partesNombradasEn(frase)
	for _, nombre := range nombreDeApartado.FindAllString(frase, -1) {
		if parte, existe := apartados[nombre]; existe {
			partes = append(partes, parte)
		}
	}
	return partes, len(partes) > 0
}

func (c CondicionMinima) exigeFueraDeLaContinua() bool {
	return slices.ContainsFunc(c, func(parte TipoEvaluacion) bool { return !parte.esContinua() })
}

func pideUnMinimo(frase string) bool {
	for _, forma := range formasDeNotaMinima {
		if donde := forma.FindStringIndex(frase); donde != nil {
			return !negacion.MatchString(frase[:donde[0]])
		}
	}
	return false
}
