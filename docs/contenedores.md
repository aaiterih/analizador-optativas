# Elección de la imagen base

## Criterio de búsqueda
He buscado en Docker Hub con `docker search golang`. De las imágenes que salen me quedo con las que tienen la etiqueta `latest` actualizada el 8 de diciembre de 2026 o después, que es cuando salió Go 1.27.5. Las demás pueden traer una versión de Go anterior.

También busco imágenes de sistema operativo sin Go, en las que instalo yo Go y just. Uso los mismos sistemas sobre los que están hechas las imágenes de Go que he encontrado. Así puedo comparar instalar Go yo con usar la imagen que ya lo trae.

## Criterio de aceptación
La imagen tiene que pasar los tests con la orden con la que se va a probar:

    docker run -u 1001 -t -v `pwd`:/app/test aitorih/analizador-optativas

Esa orden monta el repositorio en `/app/test` sin permiso de escritura y lanza la imagen con un usuario que no es el suyo. Así que la imagen no puede escribir nada en ese directorio.

Tiene que usar la última versión estable de Go con una etiqueta que la siga, sin fijar ningún número. Así los tests comprueban el proyecto con la versión de Go que se publica.

Tiene que estar hecha sobre una versión estable del sistema y no sobre una en desarrollo, porque esa cambia cada día y podría dejar de funcionar sin haber cambiado nada del proyecto.

## Criterio de elección
La imagen se construye una vez y se usa cada vez que se pasan los tests. Por eso elijo el tiempo que tarda en pasar los tests. Lo mido con hyperfine sobre la imagen ya construida.

Si empatan, porque sus rangos de media ± σ se solapan, elijo la que menos hay que descargar. En GitHub Actions la imagen se descarga cada vez que se pasan los tests. El tamaño lo saco de la columna `CONTENT SIZE` de `docker images`.

## Candidatas
Con imagen que ya trae Go:

- `golang:latest`, sobre Debian 13.
- `golang:alpine`, sobre Alpine 3.25.
- `webhippie/golang:latest`, sobre Alpine 3.25.
- `bitnami/golang:latest`, sobre Photon OS.
- `alpinelinux/golang:latest`, sobre Alpine edge. No pasa la aceptación porque edge es la versión en desarrollo de Alpine.

De sistema operativo, en las que instalo Go y just:

- `debian:latest`
- `alpine:latest`
- `photon:latest`