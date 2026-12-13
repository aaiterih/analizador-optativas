# Herramientas de test

## Biblioteca de aserciones

### Criterios

Se aplican en orden: el primero deja fuera a las que no lo cumplen y el segundo decide entre las que quedan.

1. **Que compruebe el error con su dato aunque venga junto a otros.** Si una guía se lee mal o sus porcentajes no cuadran, la evaluación se rechaza y el error dice qué falla; si no, se daría a David una respuesta equivocada sin que nadie lo note. Al crear una evaluación, todos los fallos se devuelven a la vez con `errors.Join`, y cada error lleva el dato que lo causa, por ejemplo `PorcentajesNoSuman100Error{Suma: 80}`. La biblioteca tiene que poder comprobar que ese error, con esa suma, está entre los devueltos.
2. **Lo que tarda `go test`**, que es la F (*Fast*) de F.I.R.S.T.: los tests se lanzan cada vez que cambio el código, así que si una biblioteca los hace más lentos, ese tiempo se pierde en cada ejecución. Mido `go test -count=1`, para que no use la caché y ejecute los tests cada vez, con [hyperfine](https://github.com/sharkdp/hyperfine) (`--warmup 3 --runs 30`). Si los tiempos se solapan al sumar o restar la desviación, lo doy por empate.

### Opciones

He buscado en la sección "Testing Frameworks" de [awesome-go](https://github.com/avelino/awesome-go#testing-frameworks). Mis tests llaman a funciones del modelo y miran qué devuelven, así que solo me interesan las bibliotecas que sirven para eso. Las que están pensadas para probar APIs HTTP o JSON, como [baloo](https://github.com/h2non/baloo) o [jsonassert](https://github.com/kinbiko/jsonassert), las dejo fuera. También tengo en cuenta no usar ninguna, porque me pregunté si de verdad alguna aporta algo frente a lo que ya hago: un `if` que, si algo no cuadra, avisa con `t.Errorf`. Es lo que recomienda la [wiki de Go](https://go.dev/wiki/TestComments#assert-libraries). Las agrupo por estilo, porque cada uno escribe la misma comprobación de forma distinta:

- Sin biblioteca: `if !errors.Is(err, esperado) { t.Errorf(...) }`.
- Funciones de aserción, a las que se pasa lo obtenido y lo esperado, y comparan y marcan el fallo (`assert.ErrorIs(t, err, esperado)`): [testify `assert`](https://github.com/stretchr/testify), [gotest.tools `assert`](https://github.com/gotestyourself/gotest.tools), [is](https://github.com/matryer/is), [be](https://github.com/earthboundkid/be), [go-testdeep](https://github.com/maxatome/go-testdeep), [assert](https://github.com/go-playground/assert), [should](https://github.com/Kairum-Labs/should), [trial](https://github.com/jgroeneveld/trial), [Tt](https://github.com/vcaesar/tt), [testza](https://github.com/MarvinJWendt/testza) y [got](https://github.com/ysmood/got).
- Matchers, estilo BDD: la comprobación se construye combinando piezas que se leen como una frase (`Expect(err).To(MatchError(esperado))`): [gomega](https://github.com/onsi/gomega), [gocrest](https://github.com/corbym/gocrest), [go-testpredicate](https://github.com/maargenton/go-testpredicate) y [Hamcrest](https://github.com/rdrdr/hamcrest).
- [go-cmp](https://github.com/google/go-cmp) no la cuento: según su [README](https://github.com/google/go-cmp#readme) es un paquete para comparar si dos valores son iguales, una alternativa a `reflect.DeepEqual`, pero no marca el test como fallido. Con ella seguiría haciendo falta el `if` y el `t.Errorf`, igual que sin biblioteca.

### Pruebas

El test es el mismo para todas, uso el caso "porcentaje negativo" de [`TestNewEvaluacionOptativaErrores`](../internal/optativas/evaluacion_optativa_test.go) (Teoría 110 y Prácticas −10) y bajo Prácticas a −30 para que los porcentajes tampoco sumen 100. Así la evaluación da tres errores a la vez (dos porcentajes fuera de rango y la suma de 80), y compruebo que entre ellos está `PorcentajesNoSuman100Error{Suma: 80}`. Lo pruebo fuera del repositorio, en una carpeta temporal con una copia de mi modelo para cada opción.

**Criterio 1.** Lanzo `go test` en la copia de cada opción:

![Criterio 1 con cada opción](img/aserciones-criterio1.png)

- Pasan estándar, testify, gotest.tools, be, go-testdeep, should, testza, got, gomega y go-testpredicate: todas buscan el error con `errors.Is`, que mira dentro del `errors.Join`.
- is, assert (go-playground), trial y Tt fallan: comparan el error entero, con los tres juntos, con uno solo, así que nunca son iguales.
- gocrest falla con un `panic` de `reflect`: compara los valores por reflexión y no sabe tratar el error unido. En la captura anterior no se ve el `panic`, así que lo enseño aparte:

  ![gocrest falla con un panic](img/gocrest-panic.png)

- Hamcrest no compila: es de antes de Go 1 y usa funciones que ya no existen, como `reflect.Typeof`.

**Criterio 2.** Mido con hyperfine las diez que cumplen el criterio 1:

![Tiempo de cada opción](img/aserciones-criterio2.png)

- Sin biblioteca: 210,1 ms ± 10,4
- should: 213,2 ms ± 7,6
- be: 213,4 ms ± 7,6
- go-testpredicate: 230,0 ms ± 7,6
- go-testdeep: 258,3 ms ± 9,7
- gotest.tools: 264,6 ms ± 8,8
- testza: 290,1 ms ± 12,4
- testify: 378,1 ms ± 12,4
- got: 396,1 ms ± 13,8
- gomega: 410,5 ms ± 11,7

### Decisión

No usar biblioteca, should y be empatan: sus tiempos se solapan con la desviación. Las demás tardan más incluso contando la desviación. [`should.BeErrorIs`](https://github.com/Kairum-Labs/should/blob/main/assert/assertions.go) y [`be.ErrorIs`](https://github.com/earthboundkid/be/blob/main/error.go#L9-L14) hacen lo mismo que `errors.Is`, que es lo que usan por dentro, así que añadir una no aporta nada. No uso biblioteca de aserciones.

## Marco de test

### Criterios

1. **Que pueda lanzar los casos en paralelo** (la I de F.I.R.S.T.): si los casos pasan en paralelo, ninguno depende de otro. El que no lo permita queda fuera.
2. **Lo que tarda `go test`**, medido igual que en las aserciones.

### Opciones

Vuelvo a awesome-go, pero ahora busco lo que organiza los tests: agrupar casos con un nombre, escribirlos en estilo BDD o preparar algo antes de cada test. Y comparo con lo que ya trae Go, el paquete `testing`:

- Tablas de casos con `t.Run`: [`testing`](https://pkg.go.dev/testing).
- BDD, en el que el test se escribe como una descripción de lo que debe pasar: [Ginkgo](https://github.com/onsi/ginkgo), [goblin](https://github.com/franela/goblin), [gospecify](https://github.com/stesla/gospecify) y [testcase](https://github.com/adamluzsi/testcase) con `Describe`/`It` o parecidos; [GoConvey](https://github.com/smartystreets/goconvey) con `Convey`/`So`; [gogiven](https://github.com/corbym/gogiven) con `Given`/`When`/`Then`; [biff](https://github.com/fulldump/biff) con alternativas anidadas, y [godog](https://github.com/cucumber/godog) con escenarios en un fichero `.feature`.
- Suites con preparación antes y después: [`suite` de testify](https://github.com/stretchr/testify#suite-package), [gocheck](https://github.com/go-check/check), [gosuite](https://github.com/pavlo/gosuite), [Testo](https://github.com/ozontech/testo) y [axiom](https://github.com/Nikita-Filonov/axiom).

No pruebo [gherkingen](https://github.com/hedhyw/gherkingen), porque no lanza los tests: genera código de `testing` a partir de un `.feature`. Tampoco [fixenv](https://github.com/rekby/fixenv), que es una biblioteca de fixtures para usar dentro de los tests de `testing`.

### Pruebas

Paso el test de errores de `newEvaluacionOptativa` (4 casos) a cada marco, intentando lanzar los casos en paralelo. Para ver si lo consigue, en esta prueba cada caso espera 1 segundo: si van en paralelo, el test tarda 1 s; si van de uno en uno, 4 s.

**Criterio 1.** Lanzo cada uno con `go test`:

![Paralelo con go test en cada marco](img/marcos-paralelo.png)

- Lo permiten `testing`, testcase, Testo y axiom, con su forma propia de marcar los casos como paralelos; GoConvey, gogiven y gosuite, metiendo cada caso en un `t.Run` con `t.Parallel()`; y godog, con la opción `Concurrency`. Todos tardan alrededor de 1 s.
- La suite de testify no lo permite, como dice [su README](https://github.com/stretchr/testify#suite-package) ("The suite package does not support parallel tests"): 4,046 s aunque se llame a `Parallel()`.
- goblin, gocheck y biff no tienen forma de lanzar los casos en paralelo: unos 4 s.
- Ginkgo con `go test` los lanza de uno en uno (4,031 s). Solo van en paralelo con su propia orden, `ginkgo -p`, que tarda 1,85 s:

  ![Ginkgo en paralelo con su orden](img/ginkgo-paralelo.png)

  Pero esa orden no cumple el criterio del test runner (ver más abajo), porque falla con el repositorio en solo lectura, así que Ginkgo queda fuera.
- gospecify no compila: tiene dos paquetes distintos en la misma carpeta.

  ![gospecify no compila](img/gospecify.png)

**Criterio 2.** Mido con hyperfine los ocho que cumplen el criterio 1, ya sin la espera:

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

`testing` es el más rápido y sin empate: llega como mucho a 221,2 ms y el siguiente, GoConvey, no baja de 225,8 ms. Uso `testing`.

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