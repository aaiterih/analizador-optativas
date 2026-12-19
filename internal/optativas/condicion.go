package optativas

import (
	"regexp"
	"slices"
	"strings"
)

type TipoCondicion string

const (
	NotaMinima   TipoCondicion = "nota_minima"
	AprobarParte TipoCondicion = "aprobar_parte"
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
}

type CondicionMinima struct {
	tipo   TipoCondicion
	partes []TipoEvaluacion
}

func newCondicionMinima(frase string, apartados map[string]TipoEvaluacion) (CondicionMinima, bool) {
	frase = strings.ToLower(frase)
	tipo, hayCondicion := tipoDeCondicion(frase)
	if !hayCondicion {
		return CondicionMinima{}, false
	}
	partes := partesNombradasEn(frase)
	for _, nombre := range nombreDeApartado.FindAllString(frase, -1) {
		if parte, existe := apartados[nombre]; existe && !slices.Contains(partes, parte) {
			partes = append(partes, parte)
		}
	}
	if len(partes) == 0 {
		return CondicionMinima{}, false
	}
	return CondicionMinima{tipo: tipo, partes: partes}, true
}

func tipoDeCondicion(frase string) (TipoCondicion, bool) {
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
