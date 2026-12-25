# Imagen para pasar los tests

## Criterio de búsqueda
Las imágenes las busco en Docker Hub. Para las que ya traen Go uso `docker search golang`. Solo me sirven las que tienen la etiqueta `latest` actualizada desde el 8 de diciembre de 2026, el día que salió Go 1.27.5. Las demás pueden traer un Go anterior.

`amd64/golang`, `arm64v8/golang` y las demás de ese tipo son la imagen oficial `golang` para cada arquitectura. En mi ordenador `amd64/golang` es la misma imagen que `golang`, así que no la pruebo aparte. De `golang` pruebo también su variante `alpine`, que sigue a la última versión de Go igual que `latest`.

Además pruebo a instalar yo Go y just en imágenes de sistema operativo. Uso Debian, Alpine y Photon, que son los sistemas de las imágenes de Go que he encontrado. Así comparo instalarlo yo con usar una imagen que ya lo trae.

## Criterio de aceptación
La imagen tiene que ser oficial de Docker o llevar más de un año publicada en Docker Hub, para no usar la de alguien que se acaba de crear la cuenta. También tiene que pasar los tests con la orden con la que se va a probar:

    docker run -u 1001 -t -v `pwd`:/app/test aitorih/analizador-optativas

Esa orden monta el repositorio en `/app/test` y lanza la imagen con un usuario que no es el suyo y que puede no tener permiso para escribir ahí. Así que los tests tienen que pasar sin escribir nada en ese directorio.

Tiene que usar la última versión estable de Go sin fijar ningún número. Así los tests comprueban el proyecto con la versión de Go que se publica.

Tiene que estar hecha sobre una versión estable del sistema y no sobre una en desarrollo, porque esa cambia a menudo y podría dejar de funcionar sin haber cambiado nada del proyecto.

## Criterio de elección
Lo que se repite es pasar los tests, porque la imagen se construye pocas veces y se usa muchas. Por eso elijo por el tiempo que tardan los tests. Lo mido con hyperfine sobre la imagen ya construida. Casi todo ese tiempo está compilando, y no debería cambiar de una imagen a otra porque todas tienen el mismo Go.

Ese tiempo no cuenta la descarga, y en la integración continua la imagen se descargará cada vez. Por eso, si empatan, porque sus rangos de media ± σ se solapan, me quedo con la que menos ocupa al descargarla. Es la columna `CONTENT SIZE` de `docker images`.

## Candidatas
Cada una enlaza a su página de Docker Hub y al commit con su `Dockerfile`.

Con imagen que ya trae Go:

- [`golang:latest`](https://hub.docker.com/_/golang), sobre Debian 13. Commit [ee5fcb6](https://github.com/aaiterih/analizador-optativas/commit/ee5fcb6).
- [`golang:alpine`](https://hub.docker.com/_/golang), sobre Alpine 3.25. Commit [3fc271f](https://github.com/aaiterih/analizador-optativas/commit/3fc271f).
- [`webhippie/golang:latest`](https://hub.docker.com/r/webhippie/golang), sobre Alpine 3.25. Commit [d8db910](https://github.com/aaiterih/analizador-optativas/commit/d8db910).
- [`bitnami/golang:latest`](https://hub.docker.com/r/bitnami/golang), sobre Photon OS. Commit [7adf510](https://github.com/aaiterih/analizador-optativas/commit/7adf510).

De sistema operativo, en las que instalo Go y just:

- [`debian:latest`](https://hub.docker.com/_/debian). Commit [6d29547](https://github.com/aaiterih/analizador-optativas/commit/6d29547).
- [`alpine:latest`](https://hub.docker.com/_/alpine). Commit [398b8e1](https://github.com/aaiterih/analizador-optativas/commit/398b8e1).
- [`photon:latest`](https://hub.docker.com/_/photon). Commit [d717b46](https://github.com/aaiterih/analizador-optativas/commit/d717b46).

## Pruebas
Con todas pasan los tests con la orden del criterio de aceptación.

En `debian` y `photon` el Go de su gestor de paquetes no es el último, así que lo bajo de go.dev. En `alpine` ahora sí lo es, pero cada versión de Alpine se queda con su Go y la 3.23 sigue en Go 1.25, así que también lo bajo de go.dev. En `bitnami/golang` y `photon` just no está en su gestor de paquetes, así que lo bajo con su instalador.

## Mediciones
Lanzo cada imagen con hyperfine, 3 veces para calentar y 30 para medir. Uso la orden del guion con tres cambios iguales para todas. Quito `-t`, que da un terminal al contenedor y solo cambia cómo se ve la salida, porque hyperfine no la enseña. Añado `--rm` para borrar cada contenedor al acabar y `:ro` para que el directorio sea de solo lectura.

![Tiempo de pasar los tests con cada imagen](img/contenedores-tiempo.png)

- `golang:latest`: 6,156 s ± 0,099 s
- `alpine:latest`: 6,220 s ± 0,093 s
- `bitnami/golang`: 6,226 s ± 0,158 s
- `debian:latest`: 6,388 s ± 0,436 s
- `photon:latest`: 6,404 s ± 0,505 s
- `webhippie/golang`: 6,424 s ± 0,555 s
- `golang:alpine`: 6,938 s ± 0,459 s

Todas empatan con `golang:latest`, que es la más rápida, menos `golang:alpine`. En `webhippie/golang`, `debian:latest` y `photon:latest` alguna vez los tests tardaron bastante más de lo normal, y hyperfine avisa de ello.

## Elección
Como empatan seis, miro cuánto ocupa al descargarla cada imagen ya construida:

![Tamaño de cada imagen](img/contenedores-tamano.png)

- `alpine:latest`: 76,9 MB
- `golang:alpine`: 77,1 MB
- `photon:latest`: 107 MB
- `debian:latest`: 124 MB
- `bitnami/golang`: 255 MB
- `webhippie/golang`: 261 MB
- `golang:latest`: 319 MB

Elijo `alpine:latest`, que es la que menos ocupa de las que empatan.

En el `Dockerfile` final bajo Go con el usuario sin privilegios y no como root. Ocupa lo mismo, 76,9 MB.
