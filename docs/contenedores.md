# Imagen para pasar los tests

## Criterio de búsqueda
Las imágenes las busco en Docker Hub. Para las que ya traen Go uso `docker search golang`, y además busco `go` entre las que Docker Hub marca como de código abierto, que son de proyectos que patrocina Docker. Solo me sirven las que tienen la etiqueta `latest` actualizada desde el 8 de diciembre de 2026, el día que salió Go 1.27.5. Las demás pueden traer un Go anterior.

Además pruebo a instalar yo Go y just en una imagen que solo trae el sistema operativo, para compararlo con usar una que ya trae Go. Uso Debian, Alpine y Photon, porque son sistemas que usan las imágenes de Go que he encontrado y tienen imagen oficial de Docker.

## Criterio de aceptación
Tiene que usar la última versión estable de Go sin fijar ningún número. Así los tests comprueban el proyecto con la versión de Go que se publica.

El sistema operativo de la imagen tiene que ser una versión estable y no una en desarrollo, porque esa cambia a menudo y podría dejar de funcionar sin haber cambiado nada del proyecto.

## Criterio de elección
Elijo la imagen que menos tarda de media en total, contando lo que tarda en descargarse y en pasar los tests. En la integración continua cada vez se usa una máquina nueva, así que siempre hay que descargarla.

Si los tiempos de varias se solapan con los de la más rápida, cuento que empatan. Elijo la que menos descargas tiene en Docker Hub, para probar una distinta de las que usa casi todo el mundo.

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
- [`photon:latest`](https://hub.docker.com/_/photon). Commit [656dab3](https://github.com/aaiterih/analizador-optativas/commit/656dab3).

## Pruebas
En las de sistema operativo bajo Go de go.dev, para tener siempre la última versión. just lo instalo con el gestor de paquetes, menos en `bitnami/golang`, `openeuler/go` y `photon`, que no lo tienen y lo bajo con su instalador. No uso el instalador en todas porque necesita `bash` y `curl`, y Alpine no los trae.

## Mediciones
Las he medido todas en la misma máquina, 10 veces cada una, con [este workflow](https://github.com/aaiterih/analizador-optativas/commit/95ed1e9). Los tiempos salen de [esta ejecución](https://github.com/aaiterih/analizador-optativas/actions/runs/53146895997):

![Tiempo de descargar cada imagen y pasar los tests](img/contenedores-tiempo.png)

- `alpine:latest`: 10,921 s ± 0,383 s
- `photon:latest`: 11,146 s ± 0,222 s
- `golang:alpine`: 11,683 s ± 1,183 s
- `debian:stable-slim`: 11,705 s ± 0,417 s
- `debian:latest`: 12,337 s ± 0,170 s
- `bitnami/golang`: 16,818 s ± 0,161 s
- `webhippie/golang`: 17,023 s ± 0,318 s
- `openeuler/go`: 17,399 s ± 0,889 s
- `golang:latest`: 18,155 s ± 0,423 s

## Elección
`alpine:latest`, `photon:latest`, `golang:alpine` y `debian:stable-slim` empatan, porque sus tiempos se solapan. Me quedo con `photon:latest`, que tiene unos 19 millones de descargas en Docker Hub. Las otras pasan de los 1.000 millones.
