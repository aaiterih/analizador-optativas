# Herramientas de test

Para los tests he elegido tres piezas: la **biblioteca de aserciones**, que compara lo obtenido con lo esperado; el **marco de test**, que organiza los tests en grupos y tablas de casos; y el **test runner**, que encuentra los tests, los ejecuta y da el informe.

Las he probado en mi equipo (WSL con Ubuntu), escribiendo el mismo test con cada opción en una copia del proyecto fuera del repositorio, y midiendo las líneas del test y el tiempo medio de 20 ejecuciones de `go test -count=1`. El test de aserciones comprueba que `NewEvaluacionOptativa` devuelve un error concreto y que `OptativasDeContinua` devuelve el mapa esperado; el de marcos comprueba dos casos de `OptativasDeContinua` con una preparación común. El tiempo medio es el `real` de las 20 ejecuciones dividido entre 20.

![Líneas y tiempo de cada prueba](img/medicion-tests.png)

## Biblioteca de aserciones

**Búsqueda:** herramientas para comprobar resultados en un test, en la biblioteca estándar y en la sección de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing).

**Aceptación:** que pueda comprobar un error concreto. Mis tests esperan errores como `ErrPorcentajesNoSuman100`, y `NewEvaluacionOptativa` puede devolver varios a la vez con `errors.Join`.

**Elección:** entre las que cumplen la aceptación, 1) el tiempo que tarda el mismo test y 2) las líneas que hacen falta para escribir las mismas comprobaciones.

- **[`testing`](https://pkg.go.dev/testing)**: no es una biblioteca de aserciones, porque no trae funciones para comparar. La alternativa en la biblioteca estándar es comparar con [`errors.Is`](https://pkg.go.dev/errors#Is) y [`maps.Equal`](https://pkg.go.dev/maps#Equal) dentro de un `if` y avisar con `t.Errorf`. Tiempo: 0,21 s · Líneas: 21

- **[testify](https://github.com/stretchr/testify)** (`assert.ErrorIs`, `assert.Equal`). Tiempo: 0,26 s · Líneas: 17

- **[gomega](https://onsi.github.io/gomega/)** (`MatchError`, `Equal`). Tiempo: 0,42 s · Líneas: 18

- **[go-cmp](https://pkg.go.dev/github.com/google/go-cmp/cmp)**: no es una biblioteca de aserciones, sino de comparación de valores (`cmp.Diff`), así que no la tengo en cuenta.

**Elegida: las comparaciones de la biblioteca estándar**, sin biblioteca de aserciones. Es la más rápida; testify y gomega ahorran 4 y 3 líneas, pero tardan más porque se compilan con el test.

## Marco de test

**Búsqueda:** marcos que organicen los tests en grupos y tablas, en la biblioteca estándar y en la sección de marcos de test de [Awesome Go](https://github.com/avelino/awesome-go#testing-frameworks).

**Aceptación:** que permita agrupar casos de prueba y compartir el código que los prepara.

**Elección:** entre los que cumplen la aceptación, 1) las líneas que hacen falta para escribir el mismo test y 2) el tiempo que tarda.

- **[`testing`](https://pkg.go.dev/testing)**: agrupa casos con [`t.Run`](https://pkg.go.dev/testing#T.Run) y comparte la preparación con funciones de ayuda marcadas con [`t.Helper`](https://pkg.go.dev/testing#T.Helper). Líneas: 23 · Tiempo: 0,21 s

- **[Ginkgo](https://onsi.github.io/ginkgo/)**: agrupa con `Describe` e `It` y comparte la preparación con `BeforeEach`. Necesita un arranque por paquete (`RegisterFailHandler` y `RunSpecs`). Líneas: 30 · Tiempo: 0,57 s

- **[goblin](https://github.com/franela/goblin)**: agrupa con `Describe` e `It`, igual que Mocha en JavaScript, y comparte la preparación con `BeforeEach`. Líneas: 28 · Tiempo: 0,21 s

**Elegido: `testing`**, que necesita menos líneas y tarda lo mismo que goblin.

## Test runner

**Búsqueda:** programas que ejecutan tests de Go, en la orden que trae Go y en la sección de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing).

**Aceptación:** 1) que no escriba en el repositorio o se pueda configurar para escribir fuera, porque en el objetivo 5 no se podrá; 2) que se pueda lanzar desde el `justfile`. Lo comprobé ejecutando cada uno sobre una copia del repositorio sin permisos de escritura (gotest, en su propia captura):

![Runners con el repositorio en solo lectura](img/solo-lectura.png)

**Elección:** entre los que cumplen la aceptación, 1) el tiempo medio de ejecutar los tests del proyecto (10 ejecuciones con `-count=1`, para que no use la caché) y 2) la información que da cuando falla un test: cuál ha fallado, en qué fichero y línea, y si da un recuento de cuántos han fallado de cuántos.

![Tiempo de cada runner en 10 ejecuciones](img/medicion-runners.png)

- **[`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages)**: compila en la caché de Go (`GOCACHE`), fuera del repositorio. Tarda 0,27 s de media. Avisa de cada fallo con fichero, línea y mensaje, pero no da un recuento final.

  ![Runner go test](img/runner-go-test.png)

- **[gotest](https://github.com/rakyll/gotest)**: tarda 0,22 s de media y da la misma información que `go test`, solo que con colores.

  ![Runner gotest](img/runner-gotest.png)

- **[gotestsum](https://github.com/gotestyourself/gotestsum)**: tarda 0,22 s de media y es el que más información da, con un recuento final (`DONE 1 tests, 1 failure`).

  ![Runner gotestsum](img/runner-gotestsum.png)

- **[CLI de Ginkgo](https://onsi.github.io/ginkgo/)**: copia el binario de los tests en la carpeta del paquete y falla en solo lectura con `permission denied`. `--output-dir` no lo evita, porque solo cambia dónde van los informes. No cumple el criterio 1.

  ![Runner Ginkgo en solo lectura](img/runner-ginkgo.png)

Los tres que cumplen la aceptación tardan prácticamente lo mismo (0,05 s de diferencia como mucho), porque gotest y gotestsum llaman a `go test` por debajo.

**Elegido: gotestsum**, que tarda prácticamente lo mismo que los otros y es el único que da un recuento final. Se instala con `just install` (`go install gotest.tools/gotestsum@v1.13.0`) y se lanza con `just test`.

## F.I.R.S.T.

- **Fast:** trabajan solo con datos en memoria. Sin contar la compilación, tardan 4 ms (`go test -count=1 ./...` da `0.004s`).
- **Independent:** cada caso crea sus propios objetos; `go test -shuffle=on -count=10 ./...` los ejecuta diez veces en orden aleatorio y siempre pasan.
- **Repeatable:** `go test -count=20 ./...` pasa las veinte veces. Al principio el test de porcentajes con decimales fallaba al azar, porque los mapas se recorren en orden aleatorio y sumar decimales en distinto orden cambia el último decimal; lo arreglé comparando con una tolerancia.
- **Self-validating:** cada test compara con lo esperado y falla solo. Al cambiar `>` por `>=` en `superaUmbralContinua` falla `TestSuperaUmbralContinua`.
- **Timely:** cada test está en el mismo commit que el código del issue que comprueba.

![Comprobaciones de F.I.R.S.T.](img/first.png)

![Self-validating: el test falla al cambiar > por >=](img/autovalidacion.png)
