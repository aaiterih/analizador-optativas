# Herramientas de test

## Biblioteca de aserciones

### Criterios

Lo que tarda `go test` en compilar y ejecutar los tests, porque como voy a estar cambiando el código, si tuviera bibliotecas que me lo ejecuten más lento estaría perdiendo el tiempo, así que cuanto menos tiempo tarde mejor. Lo mido con [hyperfine](https://github.com/sharkdp/hyperfine), lanzando `go test -count=1` 30 veces después de 3 de calentamiento (`--warmup 3 --runs 30`), y si los tiempos de dos se solapan con la desviación, cuento que empatan.

### Opciones

He buscado en la sección "Testing Frameworks" de [awesome-go](https://github.com/avelino/awesome-go#testing-frameworks). En esa sección hay herramientas para otros tipos de test, así que como mis tests llaman a funciones del modelo y miran qué devuelven, solo me interesan las bibliotecas que sirven para eso. Las que están pensadas para probar APIs HTTP o JSON, como [baloo](https://github.com/h2non/baloo) o [jsonassert](https://github.com/kinbiko/jsonassert), las dejo fuera. También [go-cmp](https://github.com/google/go-cmp), porque solo dice si dos valores son iguales y no marca el test como fallido, así que seguiría necesitando el `if` con `t.Errorf`. También tengo en cuenta no usar ninguna, que es lo que literalmente recomienda la [wiki de Go](https://go.dev/wiki/TestComments#assert-libraries), porque paran el test antes de tiempo o no dicen lo que sí ha salido bien. 

- Sin biblioteca: si el error esperado no está entre los que ha devuelto la función, el test falla y dice qué esperaba y qué obtuvo `if !errors.Is(err, esperado) { t.Errorf(...) }`.
- Bibliotecas de aserciones: [testify `assert`](https://github.com/stretchr/testify), [gotest.tools `assert`](https://github.com/gotestyourself/gotest.tools), [is](https://github.com/matryer/is), [be](https://github.com/earthboundkid/be), [go-testdeep](https://github.com/maxatome/go-testdeep), [assert](https://github.com/go-playground/assert), [should](https://github.com/Kairum-Labs/should), [trial](https://github.com/jgroeneveld/trial), [Tt](https://github.com/vcaesar/tt), [testza](https://github.com/MarvinJWendt/testza), [got](https://github.com/ysmood/got), [gomega](https://github.com/onsi/gomega), [gocrest](https://github.com/corbym/gocrest), [go-testpredicate](https://github.com/maargenton/go-testpredicate) y [Hamcrest](https://github.com/rdrdr/hamcrest).

### Pruebas

En estas pruebas uso el caso de "porcentaje negativo" de [`TestNewEvaluacionOptativaErrores`](../internal/optativas/evaluacion_optativa_test.go) (Teoría 110 y Prácticas −10). Lo he probado en un directorio temporal con una copia de mi modelo.

Antes de medir el tiempo, lanzo `go test` en la copia de cada opción para ver cuáles funcionan con mi test:

![go test con cada opción](img/aserciones-go-test.png)

Con mi test pasan: sin biblioteca, testify, gotest.tools, be, go-testdeep, should, testza, got, gomega y go-testpredicate ya que todas buscan el error con `errors.Is`, que mira dentro del `errors.Join`.

is, assert (go-playground), trial y Tt fallan porque comparan el error entero con uno solo. Como el error lleva los dos juntos, nunca son iguales.

gocrest falla con un `panic` de `reflect`. Compara los valores con `reflect.DeepEqual` y ve que no son iguales. Luego intenta enseñar en qué se diferencian campo a campo, como si lo que recibe fuera un struct igual que el esperado. Pero `errors.Join` devuelve un puntero, y `reflect` no deja sacar campos de un puntero. En la captura anterior no se ve, así que lo enseño aparte:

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

### Criterios

1. **Que pueda lanzar los casos en paralelo** (la I de F.I.R.S.T.): si un caso depende de otro es más fácil que falle cuando van a la vez. El que no lo permita queda fuera.
2. **Lo que tarda `go test`**, medido igual que en las aserciones, elegiré el más rápido.

### Opciones

Vuelvo a awesome-go, pero ahora busco lo que organiza los tests: agrupar casos con un nombre, escribirlos en estilo BDD o preparar algo antes de cada test:

- Lo que trae Go: [`testing`](https://pkg.go.dev/testing).
- BDD, donde el test se escribe como una descripción de lo que debe pasar (por ejemplo `Describe`/`It` o `Given`/`When`/`Then`): [Ginkgo](https://github.com/onsi/ginkgo), [goblin](https://github.com/franela/goblin), [gospecify](https://github.com/stesla/gospecify), [testcase](https://github.com/adamluzsi/testcase), [GoConvey](https://github.com/smartystreets/goconvey), [gogiven](https://github.com/corbym/gogiven), [biff](https://github.com/fulldump/biff) y [godog](https://github.com/cucumber/godog).
- Suites, que preparan lo que necesita cada test antes de lanzarlo y lo limpian después: [`suite` de testify](https://github.com/stretchr/testify#suite-package), [gocheck](https://github.com/go-check/check), [gosuite](https://github.com/pavlo/gosuite), [Testo](https://github.com/ozontech/testo) y [axiom](https://github.com/Nikita-Filonov/axiom).

No pruebo [gherkingen](https://github.com/hedhyw/gherkingen) porque no lanza los tests, solo genera código de `testing` a partir de un `.feature`. Tampoco [fixenv](https://github.com/rekby/fixenv), que es una biblioteca de fixtures para usar dentro de los tests de `testing`.

### Pruebas

Paso 4 casos de [`TestNewEvaluacionOptativaErrores`](../internal/optativas/evaluacion_optativa_test.go) a cada marco, intentando lanzar los casos en paralelo. Para ver si lo consigue, en esta prueba cada caso espera 1 segundo cuando pongo `ESPERA=1`. Si van en paralelo, el test tarda 1 s, y si van de uno en uno, 4 s.

Primero miro si pueden lanzar los casos en paralelo con `go test`:

![Paralelo con go test en cada marco](img/marcos-paralelo.png)

`testing`, testcase, Testo, axiom, GoConvey, gogiven, gosuite y godog lanzan los casos en paralelo y tardan alrededor de 1 s.

La suite de testify no lo permite, como dice [su README](https://github.com/stretchr/testify#suite-package) ("The suite package does not support parallel tests"). goblin, gocheck y biff tampoco. Todos tardan unos 4 s.

Ginkgo con `go test` los lanza de uno en uno. Solo van en paralelo con su propia orden, `ginkgo -p`:

![Ginkgo en paralelo con su orden](img/ginkgo-paralelo.png)

Pero la orden `ginkgo` falla con el repositorio en solo lectura, que es el criterio del test runner (ver más abajo), así que Ginkgo queda fuera.

gospecify no compila porque tiene dos paquetes distintos en la misma carpeta:

![gospecify no compila](img/gospecify.png)

Después mido con hyperfine el tiempo de los ocho que van en paralelo, ya sin la espera:

![Tiempo de los marcos que van en paralelo](img/marcos-tiempo.png)

- `testing`: 213,8 ms ± 7,4
- GoConvey: 232,2 ms ± 6,4
- gosuite: 232,7 ms ± 7,5
- axiom: 236,8 ms ± 9,4
- Testo: 250,3 ms ± 6,4
- gogiven: 256,6 ms ± 5,2
- godog: 367,7 ms ± 14,7
- testcase: 707,6 ms ± 8,1

### Decisión

`testing` es el más rápido y sin empate: llega como mucho a 221,2 ms y ningún otro baja de 225,2 ms (gosuite). Uso `testing`.

## Test runner

### Criterio

**Que no escriba en el repositorio**, o que deje elegir dónde lo hace. En el objetivo 5 el directorio del proyecto se monta [protegido contra escritura](https://github.com/JJ/IV/blob/master/documentos/proyecto/5.Docker.md), así que un runner que escriba en él no podrá lanzar los tests.

### Opciones

Busco órdenes que encuentren los tests, los compilen, los lancen y digan cuáles fallan. Go trae `go test`, y Ginkgo tiene la suya, `ginkgo`. [gotest](https://github.com/rakyll/gotest) y [gotestsum](https://github.com/gotestyourself/gotestsum) no los cuento: por debajo ejecutan `go test` y cambian cómo se ve la salida, pero quien lanza los tests sigue siendo `go test`. Tampoco cuento la orden `goconvey`, porque no lanza los tests desde la terminal: abre una web donde se ven los resultados. Los tests de GoConvey se lanzan con `go test`, como en el marco de test.

- [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages)
- [`ginkgo`](https://onsi.github.io/ginkgo/)

### Pruebas

Lanzo cada uno sobre una copia del repositorio sin permisos de escritura (`chmod -R a-w`):

![Runners con el repositorio en solo lectura](img/solo-lectura.png)

- `go test` compila en la caché de Go (`GOCACHE`), fuera del repositorio, y pasa los tests.
- `ginkgo` copia el binario de los tests en la carpeta del paquete y falla con `permission denied`. `--output-dir` solo cambia dónde van los informes, así que no lo evita:

  ![Ginkgo con --output-dir en solo lectura](img/runner-ginkgo.png)

### Decisión

Solo `go test` cumple el criterio. Se lanza con `just test`.