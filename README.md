# Analizador de Guías Docentes: Elección de Optativas

## Descripción del Problema
Cada año, al realizar la automatrícula, los estudiantes de los últimos cursos de ingeniería informática de la ETSIIT tenemos una gran oferta de asignaturas optativas que podemos elegir. Cada alumno tiene un perfil y unos gustos distintos: unos buscan asignaturas donde el mayor peso de la nota caiga en la parte práctica, otros prefieren evitar los exámenes finales, otros necesitan saber si existen condiciones de "nota mínima" o asistencia obligatoria, etc.

El problema es que toda esta información está dentro de guías docentes en PDF y comparar las opciones disponibles para encontrar las que más le guste a cada uno de los estudiantes necesita que se descarguen todos los documentos y que revisen cada una de las páginas para encontrar el apartado de evaluación. Este proceso consume tanto tiempo que hace imposible analizar todas las opciones, lo que provoca que los alumnos se matriculen a ciegas o basándose solo en el nombre de la asignatura.

## Validación (Tarjeta de Rol)
![Fotografía de la tarjeta de rol](tarjeta-rol.jpg)

## ¿Qué datos existen ya?
Toda la información necesaria para resolver este problema ya existe de forma pública en los documentos oficiales de la universidad. Por lo que, para solucionar este problema no se pedirá que el estudiante inserte los datos de las asignaturas a mano.

## Fuente de datos:
* [Guías Docentes Firmadas](https://grados.ugr.es/informacion/guias-docentes-firmadas/2025-2026/grado-ingenieria-informatica)

## Necesidad de Lógica de Negocio
Este problema no se soluciona simplemente guardando y buscando archivos por título. Como la información de los PDF está diseñada para lectura humana y no estructurada en una base de datos, la solución requiere interpretar texto y realizar cálculos:

1. **Extracción:** Es necesario escanear el texto de las guías docentes que se encuentran en el servidor.
2. **Análisis:** Usando diferentes reglas, se debe localizar la metodología y la evaluación, cogiendo las distintas variables (porcentajes de teoría/práctica, menciones a trabajos, notas mínimas, etc.) y transformando texto en datos estructurados.
3. **Cálculo y Generación de resultados:** El programa coge todos esos datos extraídos y los cruza con las preferencias personales de cada estudiante (ej. "dar máxima prioridad a evaluación continua"). Con esa información, calcula una puntuación para cada asignatura y te devuelve una lista ordenada con las optativas que mejor encajan con lo que buscas.

## Cómo se resuelve la HU001

David, en la [HU001](docs/historias-de-usuario.md), quiere encontrar optativas que se aprueben con evaluación continua, sin jugárselo todo a un único examen final. Para responderle, la entrada es `OptativasDeContinua`, de `OfertaOptativas` ([internal/optativas/oferta_optativas.go](internal/optativas/oferta_optativas.go)).

`OfertaOptativas` es la entidad del proyecto: reúne las optativas de un curso académico, cada una identificada por su código oficial de asignatura y con la forma en que se evalúa. Esa forma de evaluar (`EvaluacionOptativa`) se rechaza al crearla si no tiene sentido: porcentajes que no suman 100 o que se salen de 0 a 100, o condiciones sobre una parte que la asignatura no tiene. Las evaluaciones solo se crean a través de la oferta, con `IncorporarEvaluacion`.

Con eso, para cada optativa:

1. Sumo lo que pesan prácticas, trabajos, entregables y participación.
2. Si pasa del 50 %, la optativa es de evaluación continua, como dice el criterio de aceptación de la HU001.
3. Miro si pide alguna condición mínima, como una nota mínima en teoría o aprobar las prácticas, porque entonces la continua por sí sola no basta.

El resultado dice, de cada optativa de continua, si se aprueba solo con la continua (`SoloContinua`) o si además hay que cumplir una condición (`ContinuaConCondicionMinima`). Las que no son de continua no aparecen.

Para comprobarlo con casos reales, los tests usan los datos de dos [guías docentes de 2025-2026](https://grados.ugr.es/informacion/guias-docentes-firmadas/2025-2026/grado-ingenieria-informatica): la de Compresión y Recuperación de Información Multimedia (29611FC) sale solo por continua, y la de Programación Lúdica (29611AB) pide un 5 en teoría y otro en prácticas.

## Configuración del Entorno
La justificación y capturas de pantalla de la configuración del repositorio (Git, claves SSH y perfil) se encuentran en el siguiente archivo:
[Ver configuración del repositorio](docs/configuracion.md)

## Planificación del Proyecto 
Para entender mejor los problemas reales que afrontan los estudiantes al elegir sus asignaturas optativas, planificamos el proceso utilizando perfiles de alumnos y escenarios de uso. Toda la justificación se encuentra en los siguientes documentos:
* [Perfiles de usuario (Personas)](docs/persona.md)
* [Viajes de usuario (User Journeys)](docs/user-journey.md)

Las historias de usuario  y los Milestones se encuentran configurados y enlazados directamente en la pestaña de Issues y Milestones de este repositorio y tambien en el directorio docs:
* [Historias de usuario](docs/historias-de-usuario.md)
* [Milestones](docs/hitos.md)

## Automatización (Gestor de tareas)

El proyecto usa **[Just](https://github.com/casey/just)** para lanzar las tareas y necesita tener **[Go](https://go.dev/dl/)** instalado para descargar las dependencias y pasar las comprobaciones.

Si todavía no tienes Just instalado, puedes seguir la [guía oficial de instalación](https://just.systems/man/en/packages.html) o instalarlo en Linux con:

```bash
curl --proto '=https' --tlsv1.2 -sSf https://just.systems/install.sh | sudo bash -s -- --to /usr/local/bin
```

Para descargar las dependencias del proyecto:

```bash
just install
```

Para comprobar que el código está bien y no tiene errores de sintaxis:

```bash
just check
```

Para lanzar los tests:

```bash
just test
```