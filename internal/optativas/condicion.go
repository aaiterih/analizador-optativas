package optativas

import (
	"regexp"
	"slices"
	"strings"
)

var (
	nombreDeApartado = regexp.MustCompile(`\be\d+\b`)
	negacion         = regexp.MustCompile(`\b(no se exigen?|sin)\b`)
)

var formasDeNotaMinima = []*regexp.Regexp{
	regexp.MustCompile(`al menos,? (un |una )?(\d|la mitad)`),
	regexp.MustCompile(`(mayor|superior)(es)? o igual(es)? (a|que) \d`),
	regexp.MustCompile(`igual(es)? o (mayor|superior)(es)? (a|que|de) \d`),
	regexp.MustCompile(`mínimo exigido|nota mínima|calificación mínima`),
	regexp.MustCompile(`aprobar (tanto |ambas |cada una de )?(la |las )?(parte|teor|práctic)`),
}

type CondicionMinima []TipoEvaluacion

func newCondicionMinima(frase string, apartados map[string]TipoEvaluacion) (CondicionMinima, bool) {
	if !pideUnMinimo(frase) {
		return nil, false
	}
	partes := partesNombradasEn(frase)
	for _, nombre := range nombreDeApartado.FindAllString(frase, -1) {
		if parte, existe := apartados[nombre]; existe && !slices.Contains(partes, parte) {
			partes = append(partes, parte)
		}
	}
	return partes, len(partes) > 0
}

func (c CondicionMinima) exigeFueraDeLaContinua() bool {
	return slices.ContainsFunc(c, func(parte TipoEvaluacion) bool { return !parte.esContinua() })
}

func pideUnMinimo(frase string) bool {
	if antes, _, hayMinimos := strings.Cut(frase, "mínimos"); hayMinimos {
		return !negacion.MatchString(antes)
	}
	for _, forma := range formasDeNotaMinima {
		if donde := forma.FindStringIndex(frase); donde != nil {
			return !negacion.MatchString(frase[:donde[0]])
		}
	}
	return false
}
