# Herramientas de test

## Biblioteca de aserciones

### Criterio

Lo que tarda `go test` en compilar y ejecutar los tests, porque como voy a estar cambiando el código, si tuviera bibliotecas que me lo ejecuten más lento estaría perdiendo el tiempo, así que cuanto menos tiempo tarde mejor. Lo mido con [hyperfine](https://github.com/sharkdp/hyperfine), lanzando `go test -count=1` 30 veces después de 3 de calentamiento (`--warmup 3 --runs 30`), y si los tiempos de dos se solapan con la desviación, cuento que empatan.

### Opciones

He buscado en la sección "Testing Frameworks" de [awesome-go](https://github.com/avelino/awesome-go#testing-frameworks). En esa sección hay herramientas para otros tipos de test, así que como mis tests llaman a funciones del modelo y miran qué devuelven, solo me interesan las bibliotecas que sirven para eso. Las que están pensadas para probar APIs HTTP o JSON, como [baloo](https://github.com/h2non/baloo) o [jsonassert](https://github.com/kinbiko/jsonassert), las dejo fuera. También [go-cmp](https://github.com/google/go-cmp), porque no es una biblioteca de aserciones, no comprueba nada ni marca el test como fallido. También tengo en cuenta no usar ninguna, que es lo que literalmente recomienda la [wiki de Go](https://go.dev/wiki/TestComments#assert-libraries), porque paran el test antes de tiempo o no dicen lo que sí ha salido bien.

- Sin biblioteca: si el error esperado no está entre los que ha devuelto la función, el test falla y dice qué esperaba y qué obtuvo `if !errors.Is(err, esperado) { t.Errorf(...) }`.
- Bibliotecas de aserciones: [testify `assert`](https://github.com/stretchr/testify), [gotest.tools `assert`](https://github.com/gotestyourself/gotest.tools), [is](https://github.com/matryer/is), [be](https://github.com/earthboundkid/be), [go-testdeep](https://github.com/maxatome/go-testdeep), [assert](https://github.com/go-playground/assert), [should](https://github.com/Kairum-Labs/should), [trial](https://github.com/jgroeneveld/trial), [Tt](https://github.com/vcaesar/tt), [testza](https://github.com/MarvinJWendt/testza), [got](https://github.com/ysmood/got), [gomega](https://github.com/onsi/gomega), [gocrest](https://github.com/corbym/gocrest), [go-testpredicate](https://github.com/maargenton/go-testpredicate) y [Hamcrest](https://github.com/rdrdr/hamcrest).

### Pruebas

En estas pruebas uso el caso de "porcentaje negativo" de [`TestNewEvaluacionOptativaErrores`](../internal/optativas/evaluacion_optativa_test.go) (Teoría 110 y Prácticas −10). Lo he probado en un directorio temporal con una copia de mi modelo.

Antes de medir el tiempo, lanzo `go test` en la copia de cada opción para ver cuáles funcionan con mi test:

![go test con cada opción](img/aserciones-go-test.png)

Con mi test pasan: sin biblioteca, testify, gotest.tools, be, go-testdeep, should, testza, got, gomega y go-testpredicate ya que todas buscan el error con `errors.Is`, que mira dentro del `errors.Join`.

is, assert (go-playground), trial y Tt fallan porque comparan el error entero con uno solo. Como el error lleva los dos juntos, nunca son iguales.

gocrest falla con un `panic` de `reflect`. En la captura anterior no se ve, así que lo enseño aparte:

![gocrest falla con un panic](img/gocrest-panic.png)

Hamcrest no compila porque es de antes de Go 1 y usa funciones que ya no existen, como `reflect.Typeof`.

Mido el tiempo con hyperfine de las diez que funcionan:

![Tiempo de cada opción](img/aserciones-10.png)

- Sin biblioteca: 197,4 ms ± 5,9
- be: 199,8 ms ± 4,0
- go-testpredicate: 204,8 ms ± 7,2
- should: 206,4 ms ± 8,3
- go-testdeep: 252,9 ms ± 7,9
- gotest.tools: 255,8 ms ± 8,4
- testza: 274,9 ms ± 5,7
- testify: 365,0 ms ± 8,3
- got: 375,3 ms ± 8,2
- gomega: 394,1 ms ± 9,8

### Decisión

Elijo no usar ninguna biblioteca. Sin biblioteca, should, be y go-testpredicate son las más rápidas y empatan entre ellas. Entre las cuatro me quedo con el estilo de Go, el `if` con `t.Errorf` que recomienda la wiki de Go, en vez de las funciones de aserción de be y should o los predicados de go-testpredicate.

## Marco de test

### Criterio

**Lo que tarda `go test`**, medido igual que en las aserciones, elegiré el más rápido. Si los tiempos de dos se solapan con la desviación, cuento que empatan.

### Opciones

Vuelvo a awesome-go, pero ahora busco lo que organiza los tests: agrupar casos con un nombre, escribirlos en estilo BDD o preparar algo antes de cada test:

- Lo que trae Go: [`testing`](https://pkg.go.dev/testing).
- BDD, donde el test se escribe como una descripción de lo que debe pasar (por ejemplo `Describe`/`It` o `Given`/`When`/`Then`): [Ginkgo](https://github.com/onsi/ginkgo), [goblin](https://github.com/franela/goblin), [gospecify](https://github.com/stesla/gospecify), [testcase](https://github.com/adamluzsi/testcase), [GoConvey](https://github.com/smartystreets/goconvey), [gogiven](https://github.com/corbym/gogiven), [biff](https://github.com/fulldump/biff) y [godog](https://github.com/cucumber/godog).
- Suites, que preparan lo que necesita cada test antes de lanzarlo y lo limpian después: [`suite` de testify](https://github.com/stretchr/testify#suite-package), [gocheck](https://github.com/go-check/check), [gosuite](https://github.com/pavlo/gosuite), [Testo](https://github.com/ozontech/testo) y [axiom](https://github.com/Nikita-Filonov/axiom).

No pruebo [gherkingen](https://github.com/hedhyw/gherkingen) porque no lanza los tests, solo genera código de `testing` a partir de un `.feature`. Tampoco [fixenv](https://github.com/rekby/fixenv), que es una biblioteca de fixtures para usar dentro de los tests de `testing`.

### Pruebas

Paso 4 casos de [`TestNewEvaluacionOptativaErrores`](../internal/optativas/evaluacion_optativa_test.go) a cada marco.

gospecify no compila porque tiene dos paquetes distintos en la misma carpeta:

![gospecify no compila](img/gospecify.png)

Después mido con hyperfine el tiempo de los que compilan:

![Tiempo de los marcos](img/marcos-tiempo.png)

- `testing`: 196,8 ms ± 8,8
- goblin: 197,8 ms ± 5,8
- biff: 204,4 ms ± 5,0
- gosuite: 216,2 ms ± 4,0
- axiom: 220,8 ms ± 5,0
- GoConvey: 221,4 ms ± 5,5
- gocheck: 229,1 ms ± 5,5
- Testo: 229,6 ms ± 6,1
- gogiven: 238,8 ms ± 7,9
- godog: 339,1 ms ± 6,6
- testify-suite: 400,2 ms ± 9,3
- Ginkgo: 481,4 ms ± 21,0
- testcase: 641,8 ms ± 13,3

### Decisión

`testing`, goblin y biff son los más rápidos y empatan. Decido usar `testing` ya que goblin y biff son BDD y traen sus propias aserciones, y yo ya he dicho anteriormente que no voy a usar biblioteca de aserciones. `testing` encaja ya que comprueba con el `if` y `t.Errorf`.

## Test runner

### Criterio

**Lo que tarda en lanzar los tests**, medido igual que en las aserciones y el marco de test, elegiré el más rápido. Si los tiempos de dos se solapan con la desviación, cuento que empatan.

### Opciones

Busco órdenes que encuentren los tests, los compilen, los lancen y digan cuáles fallan. Go trae `go test`, y Ginkgo tiene la suya, `ginkgo`. [gotest](https://github.com/rakyll/gotest) y [gotestsum](https://github.com/gotestyourself/gotestsum) no los cuento porque por debajo llaman a `go test` y solo cambian cómo se ve la salida.

- [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages)
- [`ginkgo`](https://onsi.github.io/ginkgo/)

### Pruebas

Primero compruebo que `ginkgo` lanza mis tests de `testing` sin cambiarlos:

![ginkgo lanza los tests de testing](img/ginkgo-test.png)

Después mido con hyperfine los dos sobre el repositorio. A `go test` le pongo `-count=1` para que no use los resultados guardados de la vez anterior:

![Tiempo de cada runner](img/runners-tiempo.png)

- `go test`: 213,7 ms ± 3,3
- `ginkgo`: 260,1 ms ± 3,8

### Decisión

`go test` es el más rápido y no empata con `ginkgo`: llega como mucho a 217,0 ms y `ginkgo` no baja de 256,3 ms. Uso `go test`, que se lanza con `just test`.
