# Imagen para pasar los tests

## Criterio de búsqueda
Las imágenes las busco en Docker Hub. Para las que ya traen Go uso `docker search golang`, y además busco `go` entre las que Docker Hub marca como de código abierto, que son de proyectos que patrocina Docker. Solo me sirven las que tienen la etiqueta `latest` actualizada desde el 8 de diciembre de 2026, el día que salió Go 1.27.5. Las demás pueden traer un Go anterior.

Además pruebo a instalar yo Go y just en una imagen que solo trae el sistema operativo, para compararlo con usar una que ya trae Go. Uso Debian, Alpine y Photon, porque son sistemas que usan las imágenes de Go que he encontrado y tienen imagen oficial de Docker.

## Criterio de aceptación
Tiene que usar la última versión estable de Go sin fijar ningún número. Así los tests comprueban el proyecto con la versión de Go que se publica.

Tiene que estar hecha sobre una versión estable del sistema y no sobre una en desarrollo, porque esa cambia a menudo y podría dejar de funcionar sin haber cambiado nada del proyecto.

## Criterio de elección
Elijo la imagen que menos tarda de media en total, contando lo que tarda en descargarse y en pasar los tests. En la integración continua cada vez se usa una máquina nueva, así que siempre hay que descargarla.

Lo mido en GitHub Actions, que es donde se va a usar. Uso hyperfine y borro las imágenes antes de cada medida, para que las tenga que descargar otra vez.

## Candidatas
Cada una enlaza a su página de Docker Hub y al commit con su `Dockerfile`.

Con imagen que ya trae Go:

- [`golang:latest`](https://hub.docker.com/_/golang), sobre Debian 13. Commit [ee5fcb6](https://github.com/aaiterih/analizador-optativas/commit/ee5fcb6).
- [`golang:alpine`](https://hub.docker.com/_/golang), sobre Alpine 3.25. Commit [3fc271f](https://github.com/aaiterih/analizador-optativas/commit/3fc271f).
- [`webhippie/golang:latest`](https://hub.docker.com/r/webhippie/golang), sobre Alpine 3.25. Commit [d8db910](https://github.com/aaiterih/analizador-optativas/commit/d8db910).
- [`bitnami/golang:latest`](https://hub.docker.com/r/bitnami/golang), sobre Photon OS. Commit [7adf510](https://github.com/aaiterih/analizador-optativas/commit/7adf510).
- [`openeuler/go:latest`](https://hub.docker.com/r/openeuler/go), sobre openEuler 24.03. Commit [531de5b](https://github.com/aaiterih/analizador-optativas/commit/531de5b).

De sistema operativo, en las que instalo Go y just:

- [`debian:latest`](https://hub.docker.com/_/debian). Commit [6d29547](https://github.com/aaiterih/analizador-optativas/commit/6d29547).
- [`debian:stable-slim`](https://hub.docker.com/_/debian). Commit [3882029](https://github.com/aaiterih/analizador-optativas/commit/3882029).
- [`alpine:latest`](https://hub.docker.com/_/alpine). Commit [398b8e1](https://github.com/aaiterih/analizador-optativas/commit/398b8e1).
- [`photon:latest`](https://hub.docker.com/_/photon). Commit [d717b46](https://github.com/aaiterih/analizador-optativas/commit/d717b46).

## Pruebas
Con todas pasan los tests.

En `debian` y `photon` el Go de su gestor de paquetes no es el último, así que lo bajo de go.dev. En `alpine` ahora sí lo es, pero cada versión de Alpine se queda con su Go y la 3.23 sigue en Go 1.25, así que también lo bajo de go.dev. En `bitnami/golang`, `openeuler/go` y `photon` just no está en su gestor de paquetes, así que lo bajo con su instalador.

## Mediciones
Las he medido todas en la misma máquina, 10 veces cada una, con [este workflow](https://github.com/aaiterih/analizador-optativas/commit/1d17a9c). Los tiempos salen de [esta ejecución](https://github.com/aaiterih/analizador-optativas/actions/runs/52756681659):

![Tiempo de descargar cada imagen y pasar los tests](img/contenedores-tiempo.png)

- `alpine:latest`: 13,063 s ± 0,667 s
- `photon:latest`: 13,652 s ± 0,564 s
- `debian:stable-slim`: 13,775 s ± 0,744 s
- `golang:alpine`: 14,060 s ± 1,131 s
- `debian:latest`: 14,777 s ± 0,565 s
- `bitnami/golang`: 18,619 s ± 0,449 s
- `webhippie/golang`: 19,246 s ± 0,431 s
- `openeuler/go`: 19,968 s ± 1,422 s
- `golang:latest`: 20,898 s ± 0,432 s

## Elección
Me quedo con `alpine:latest`, que es la que menos tarda de media. `photon:latest`, `debian:stable-slim` y `golang:alpine` están muy cerca, porque sus rangos se solapan con el de Alpine, pero ninguna la mejora.
