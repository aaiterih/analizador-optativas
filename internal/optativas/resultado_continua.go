package optativas

type ResultadoContinua string

const (
	NoEsContinua               ResultadoContinua = "no_es_continua"
	ContinuaConCondicionMinima ResultadoContinua = "continua_con_condicion_minima"
	SoloContinua               ResultadoContinua = "solo_continua"
)
