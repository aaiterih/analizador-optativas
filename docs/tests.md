# Herramientas de test

## Biblioteca de aserciones

### Criterio

Lo que tarda `go test` en compilar y ejecutar los tests cada vez que los lanzo, porque como voy a estar cambiando el código, si tuviera bibliotecas que me lo ejecuten más lento estaría perdiendo el tiempo, así que cuanto menos tiempo tarde mejor. No cuento la descarga de las bibliotecas, porque solo se hace una vez. Lo mido con [hyperfine](https://github.com/sharkdp/hyperfine), lanzando `go test -count=1` 30 veces después de 10 de calentamiento (`--warmup 10 --runs 30`), y si los tiempos de dos se solapan con la desviación, cuento que empatan.

### Opciones

He buscado en la sección "Testing Frameworks" de [awesome-go](https://github.com/avelino/awesome-go#testing-frameworks). En esa sección hay herramientas para otros tipos de test, así que como mis tests llaman a funciones del modelo y miran qué devuelven, solo me interesan las bibliotecas que sirven para eso. Las que están pensadas para probar APIs HTTP o JSON, como [baloo](https://github.com/h2non/baloo) o [jsonassert](https://github.com/kinbiko/jsonassert), las dejo fuera. También [go-cmp](https://github.com/google/go-cmp), que tiene una sola aserción, comparar dos valores y decir en qué se diferencian. No la necesito porque mis tests solo miran si sale un error o si un resultado es el esperado. También tengo en cuenta no usar ninguna.

- Sin biblioteca.
- Bibliotecas de aserciones: [testify `assert`](https://github.com/stretchr/testify), [gotest.tools `assert`](https://github.com/gotestyourself/gotest.tools), [is](https://github.com/matryer/is), [be](https://github.com/earthboundkid/be), [go-testdeep](https://github.com/maxatome/go-testdeep), [assert](https://github.com/go-playground/assert), [should](https://github.com/Kairum-Labs/should), [trial](https://github.com/jgroeneveld/trial), [Tt](https://github.com/vcaesar/tt), [testza](https://github.com/MarvinJWendt/testza), [got](https://github.com/ysmood/got), [gomega](https://github.com/onsi/gomega), [gocrest](https://github.com/corbym/gocrest), [go-testpredicate](https://github.com/maargenton/go-testpredicate) y [Hamcrest](https://github.com/rdrdr/hamcrest).

### Pruebas

En estas pruebas uso el caso de "porcentaje negativo" de [`TestNewEvaluacionOptativaErrores`](../internal/optativas/evaluacion_optativa_test.go) (Teoría 110 y Prácticas −10). Lo he probado en un directorio aparte con una copia de mi modelo.

Antes de medir el tiempo, lanzo `go test` en la copia de cada opción para comprobar que el test falla si está mal. En todas compruebo el error con `errors.Is`, porque mi modelo junta varios errores con `errors.Join`:

![go test con cada opción](img/aserciones-go-test.png)

Pasan todas menos Hamcrest, que no compila porque es de antes de Go 1 y usa funciones que ya no existen, como `reflect.Typeof`.

Si cambio el error esperado de −10 a −20, fallan las quince:

![go test con el error esperado cambiado](img/aserciones-fallan.png)

Mido el tiempo con hyperfine de las quince que funcionan:

![Tiempo de cada opción](img/aserciones-tiempo.png)

![Resumen de la medida](img/aserciones-resumen.png)

- Sin biblioteca: 194,0 ms ± 2,5
- assert: 194,8 ms ± 2,5
- is: 195,1 ms ± 4,0
- be: 195,2 ms ± 2,2
- gocrest: 196,5 ms ± 2,4
- should: 198,3 ms ± 5,1
- go-testpredicate: 199,0 ms ± 2,4
- trial: 201,7 ms ± 2,6
- go-testdeep: 240,6 ms ± 3,0
- gotest.tools: 242,2 ms ± 4,3
- testza: 270,1 ms ± 3,0
- Tt: 340,4 ms ± 4,2
- testify: 359,9 ms ± 7,9
- got: 368,6 ms ± 5,1
- gomega: 388,3 ms ± 6,2

En should sale un aviso de que alguna vuelta salió más lenta, pero aun así empata con sin biblioteca.

### Decisión

Sin biblioteca, assert, is, be, gocrest y should son las más rápidas y empatan, así que cualquiera vale. Elijo no usar ninguna biblioteca.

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

Paso 4 casos de [`TestNewEvaluacionOptativaErrores`](../internal/optativas/evaluacion_optativa_test.go) a cada marco, porque el marco agrupa casos y con uno no agruparía nada.

gospecify no compila porque tiene dos paquetes distintos en la misma carpeta:

![gospecify no compila](img/gospecify.png)

Después mido con hyperfine el tiempo de los que compilan:

![Tiempo de los marcos](img/marcos-tiempo.png)

- `testing`: 212,2 ms ± 3,1
- goblin: 213,1 ms ± 2,3
- biff: 219,4 ms ± 2,6
- gosuite: 229,8 ms ± 2,7
- axiom: 236,6 ms ± 3,4
- GoConvey: 236,8 ms ± 3,2
- Testo: 242,8 ms ± 3,3
- gocheck: 243,5 ms ± 4,0
- gogiven: 252,0 ms ± 3,9
- godog: 359,0 ms ± 4,6
- testify-suite: 418,0 ms ± 3,6
- Ginkgo: 509,9 ms ± 5,2
- testcase: 630,1 ms ± 9,0

### Decisión

`testing` y goblin son los más rápidos y empatan, así que cualquiera vale. Elijo `testing`.

## Test runner

### Opciones

Busco órdenes que encuentren los tests, los compilen, los lancen y digan cuáles fallan. Go trae [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages). [gotest](https://github.com/rakyll/gotest), [gotestsum](https://github.com/gotestyourself/gotestsum) y la orden de [Ginkgo](https://onsi.github.io/ginkgo/), `ginkgo`, no los cuento porque por debajo llaman a `go test`.

### Decisión

Solo queda `go test`, así que no hace falta medir nada, pasa los tests sin permisos de escritura. Lo lanzo con `just test`.

![go test sin permiso de escritura](img/runner-solo-lectura.png)
