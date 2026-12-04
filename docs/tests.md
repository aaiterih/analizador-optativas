# Herramientas de test

Para los tests he elegido tres piezas: la **biblioteca de aserciones**, que compara lo obtenido con lo esperado; el **marco de test**, que organiza los tests en grupos y tablas de casos; y el **test runner**, que encuentra los tests, los ejecuta y da el informe.

Las he probado en mi equipo (WSL con Ubuntu), escribiendo el mismo test con cada opción en una copia del proyecto fuera del repositorio, con el resultado esperado mal puesto a propósito para ver cómo avisa cada una. El test comprueba que `NewEvaluacionOptativa` devuelve un error concreto y que `OptativasDeContinua` devuelve el mapa esperado.

**Criterio común de mantenimiento:** que la herramienta haya publicado una versión en el último año. Según la [política de versiones de Go](https://go.dev/doc/devel/release#policy), cada versión tiene soporte alrededor de un año, y estas herramientas dependen de ella: las bibliotecas se compilan con mis tests y los runners leen la salida de `go test`. Las fechas las consulté con `go list -m` el 1 de diciembre de 2026, así que el límite es el 1 de diciembre de 2025: una versión anterior a esa fecha no cumple.

![Versiones de las opciones](img/versiones.png)

## Biblioteca de aserciones

**Búsqueda:** herramientas para comprobar resultados en un test, en la biblioteca estándar y en la sección de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing).

**Aceptación:** 1) que se mantenga; 2) que pueda comprobar un error concreto. Mis tests esperan errores como `ErrPorcentajesNoSuman100`, y `NewEvaluacionOptativa` puede devolver varios a la vez con `errors.Join`.

**Elección:** la que avisa mejor cuando un test falla: indica la línea, lo esperado y lo obtenido, y enseña todos los fallos del test, no solo el primero.

- **[`testing`](https://pkg.go.dev/testing)**: con [`errors.Is`](https://pkg.go.dev/errors#Is) y [`maps.Equal`](https://pkg.go.dev/maps#Equal): sin biblioteca externa. Comparo con un `if` y aviso con `t.Errorf`. Avisa de **los dos fallos** en dos líneas, con el mensaje que escribo yo.

  ![Fallo con testing](img/aserciones-testing.png)

- **[testify](https://github.com/stretchr/testify)** (`v1.12.1`, 17-08-2026): también avisa de los dos, pero repite **tres veces** el error al recorrer la cadena de `errors.Join`, y en el mapa añade los nombres de los tipos y las longitudes, todo en inglés.

  ![Fallo con testify](img/aserciones-testify.png)

- **[gomega](https://onsi.github.io/gomega/)** (`v1.44.0`, 24-09-2026): al fallar el error, imprime el contenido interno del valor, con direcciones de memoria que no ayudan a entender qué pasó. Además, con la configuración por defecto (`NewWithT`) el test se corta en el primer fallo, así que el fallo del mapa **no aparece**.

  ![Fallo con gomega](img/aserciones-gomega.png)

- **[go-cmp](https://pkg.go.dev/github.com/google/go-cmp/cmp)** (`v0.7.0`, 14-01-2025): no es una biblioteca de aserciones, sino de comparación de valores, y no cumple el mantenimiento. Aun así, da la diferencia más clara del mapa.

  ![Fallo con go-cmp](img/aserciones-cmp.png)

Con `testing` los mensajes los he escrito yo para este test. testify y gomega permiten añadir uno propio, pero se suma a su bloque, no lo sustituye.

**Elegida: `testing`**, la más clara de las que cumplen la aceptación. El precio es escribir yo las comparaciones y los mensajes.

## Marco de test

**Búsqueda:** marcos que organicen los tests en grupos y tablas, en la biblioteca estándar y en la sección de marcos de test de [Awesome Go](https://github.com/avelino/awesome-go#testing-frameworks).

**Aceptación:** 1) mantenimiento; 2) que no obligue a reescribir los tests que ya tengo.

- **[`testing`](https://pkg.go.dev/testing)**: mis tablas usan [`t.Run`](https://pkg.go.dev/testing#T.Run), así que si falla un caso sé cuál ("nota mínima de 12"), y `evaluacionValida` usa [`t.Helper`](https://pkg.go.dev/testing#T.Helper) para que el aviso apunte al test y no a la ayuda.

- **[Ginkgo](https://onsi.github.io/ginkgo/)** (`v2.34.0`, 02-11-2026): marco BDD con `Describe` e `It`. Habría que reescribir todos mis tests como especificaciones, con un arranque por paquete (`RegisterFailHandler` y `RunSpecs`) y las especificaciones en una variable de paquete (`var _ = Describe(...)`). Además, su documentación dice que "is best paired with the Gomega matcher library", y gomega ya la descarté por su aviso.

  ![Fallo con Ginkgo](img/marco-ginkgo.png)

- **[goblin](https://github.com/franela/goblin)** (03-10-2021): marco que organiza los tests como frases con `Describe` e `It`, igual que Mocha en JavaScript. Su última versión es anterior al 1 de diciembre de 2025, así que no cumple el mantenimiento.

  ![Fallo con goblin](img/marco-goblin.png)

**Elegida: `testing`**, porque mis tests ya están escritos con él. Ginkgo me obligaría a reescribirlos todos con `Describe` e `It`. Además, su documentación recomienda usarlo con gomega, que ya descarté.

## Test runner

**Búsqueda:** programas que ejecutan tests de Go, en la orden que trae Go y en la sección de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing).

**Aceptación:** 1) mantenimiento; 2) que ejecute los tests de `testing` sin cambiarlos; 3) que se pueda lanzar desde el `justfile`; 4) que no escriba en el repositorio o se pueda configurar para escribir fuera, porque en el [objetivo 5](https://jj.github.io/IV/documentos/proyecto/5.Docker) no se podrá. Lo comprobé ejecutando cada uno sobre una copia del repositorio sin permisos de escritura (gotest, en su propia captura):

![Runners con el repositorio en solo lectura](img/solo-lectura.png)

**Elección:** entre los que cumplen la aceptación, la información que da cuando falla un test: cuál ha fallado, en qué fichero y línea, y si da un recuento de cuántos han fallado de cuántos.

- **[`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages)**: cumple los cuatro criterios; compila en la caché de Go (`GOCACHE`), fuera del repositorio. Avisa de cada fallo con fichero, línea y mensaje, y con `-cover` da la cobertura (**100 %**), pero no da un recuento final. En el `justfile`: `test: go test ./...`.

  ![Runner go test](img/runner-go-test.png)

  ![Cobertura con go test](img/cobertura.png)

- **[gotest](https://github.com/rakyll/gotest)** (`v0.0.7`, 10-01-2026): cumple los cuatro criterios, pero da la misma información que `go test`, solo que con colores.

  ![Runner gotest](img/runner-gotest.png)

- **[gotestsum](https://github.com/gotestyourself/gotestsum)** (`v1.13.0`, 11-09-2025): es el que más información da, con un recuento final (`DONE 1 tests, 1 failure`), pero no cumple el mantenimiento.

  ![Runner gotestsum](img/runner-gotestsum.png)

- **[CLI de Ginkgo](https://onsi.github.io/ginkgo/)** (`v2.34.0`): por defecto copia el binario de los tests en la carpeta del paquete y falla en solo lectura con `permission denied` (criterio 4), y `--output-dir` no lo evita porque solo cambia dónde van los informes. Compilando antes los tests fuera del repositorio (`go test -c -o /tmp/...`) ya no escribe en él, pero entonces no ejecuta mis tests: como no usan Ginkgo, el binario no reconoce sus opciones (`flag provided but not defined: -ginkgo.seed`), así que tampoco cumple el criterio 2.

  ![Runner Ginkgo con mis tests en solo lectura](img/runner-ginkgo.png)

**Elegida: `go test`**, que se lanza con `just test`. Solo `go test` y gotest cumplen la aceptación, y en lo que mido dan la misma información cuando falla un test: gotest solo añade colores. Como no hay diferencia, sigo lo que pide el guion desde el [objetivo 3](https://jj.github.io/IV/documentos/proyecto/3.Automatizar): si el lenguaje tiene un estándar, primero hay que conocerlo y después seguirlo, y `go test` es la orden estándar de Go para ejecutar los tests.

## F.I.R.S.T.

- **Fast:** trabajan solo con datos en memoria. Sin contar la compilación, tardan 4 ms (`go test -count=1 ./...` da `0.004s`).
- **Independent:** cada caso crea sus propios objetos; `go test -shuffle=on -count=10 ./...` los ejecuta diez veces en orden aleatorio y siempre pasan.
- **Repeatable:** `go test -count=20 ./...` pasa las veinte veces. Al principio el test de porcentajes con decimales fallaba al azar, porque los mapas se recorren en orden aleatorio y sumar decimales en distinto orden cambia el último decimal; lo arreglé comparando con una tolerancia.
- **Self-validating:** cada test compara con lo esperado y falla solo. Al cambiar `>` por `>=` en `superaUmbralContinua` falla `TestSuperaUmbralContinua`.
- **Timely:** cada test está en el mismo commit que el código del issue que comprueba; se escribieron a la vez, no antes.

![Comprobaciones de F.I.R.S.T.](img/first.png)

![Self-validating: el test falla al cambiar > por >=](img/autovalidacion.png)