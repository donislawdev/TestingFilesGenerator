<p align="center">
  <a href="README.md">English</a> | <a href="README.zh-Hans.md">简体中文</a> | <a href="README.pt-BR.md">Português (Brasil)</a> | <b>Español</b>
</p>

# Testing Files Generator - crea archivos de prueba reales del tamaño exacto que quieras, GUI/CLI + MCP + herramientas para archivos
<p align="center">
  <b>Sígueme:</b>
  &nbsp
  <a href="https://discord.gg/bDTu8HX"><img src="https://cdn.simpleicons.org/discord/5865F2" alt="Discord" height="26" align="absmiddle"></a>
  &nbsp
  <a href="https://facebook.com/donislawdev"><img src="https://cdn.simpleicons.org/facebook/0866FF" alt="Facebook" height="26" align="absmiddle"></a>
  &nbsp
  <a href="https://x.com/donislawdev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/x/FFFFFF"><img src="https://cdn.simpleicons.org/x/000000" alt="X (Twitter)" height="26" align="absmiddle"></picture></a>
  &nbsp
  <a href="https://bsky.app/profile/donislawdev.bsky.social"><img src="https://cdn.simpleicons.org/bluesky/0285FF" alt="Bluesky" height="26" align="absmiddle"></a>
  &nbsp
 <a href="https://store.steampowered.com/developer/DonislawDev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/steam/FFFFFF"><img src="https://cdn.simpleicons.org/steam/000000" alt="Steam" height="26" align="absmiddle"></picture></a>
</p>

[![CI](https://github.com/donislawdev/TestingFilesGenerator/actions/workflows/ci.yml/badge.svg)](https://github.com/donislawdev/TestingFilesGenerator/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/donislawdev/TestingFilesGenerator?sort=semver)](https://github.com/donislawdev/TestingFilesGenerator/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/donislawdev/TestingFilesGenerator/total)](https://github.com/donislawdev/TestingFilesGenerator/releases)
[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
![Platform: Windows](https://img.shields.io/badge/platform-Windows-0078D6)
![Platform: Linux](https://img.shields.io/badge/platform-Linux-FCC624)
![Platform: macOS](https://img.shields.io/badge/platform-macOS-000000)

**Testing Files Generator** es una herramienta para ingenieros de QA y desarrolladores que
necesitan archivos reales para sus pruebas - un formulario de subida, un parser, cualquier cosa
que reciba un archivo y tenga algo que decir sobre él. Eliges uno de sus 46 formatos y el tamaño
que quieres, y obtienes **exactamente eso**: pide un PDF de 10 MB y recibirás un PDF que un lector
puede abrir, de 10 MB exactos hasta el último byte. Cada ejecución deja además un manifiesto que
dice **qué debe hacer tu sistema con cada archivo**, que es la parte que otros generadores te
dejan a ti. GUI + CLI

⭐ **Si te ha ahorrado tiempo, deja una estrella.** Así es como la próxima persona que lo necesite
para sus pruebas se entera de que existe.

## ⚡ Qué puede hacer

- **Un tamaño exacto** - pide 10485761 bytes y recibe exactamente eso.
- **46 formatos reales** - PDF, DOCX, PNG, ZIP, MP4, DICOM, Parquet y más, y cada archivo se abre
  en su propio programa.
- **Ajustes para cada formato** - 293 ajustes en total: páginas, píxeles, filas, calidad JPEG,
  contraseñas y formularios de PDF, el contenido de un archivo comprimido.
- **Archivos dañados a propósito** - cortados, sobrescritos, con basura al final o con una parte
  de un PDF dañada.
- **Empieza con un preset** - conjuntos listos para límites de tamaño, formularios de subida,
  nombres de archivo, codificaciones de texto, PDF e importación de tablas.
- **Ayuda para tu asistente de IA (MCP)** - Claude, Copilot, Codex y otros pueden crear los
  archivos por ti a través de un servidor MCP local, cuando tú lo permitas.
- **Prueba tu API** - peticiones listas para curl, Postman, Bruno, k6 y JMeter que suben los
  archivos y comprueban las respuestas.
- **Prueba alrededor de un límite** - un byte por debajo, el límite mismo y un byte por encima.
- **Di qué debería pasar** - el manifiesto de cada ejecución dice qué archivos debe aceptar tu
  sistema y cuáles debe rechazar.
- **Prueba nombres de archivo difíciles** - espacios, emojis, otros alfabetos, nombres muy largos
  y nombres que se hacen pasar por otro archivo.
- **Todo un conjunto de pruebas en una receta** - sube al repositorio un pequeño archivo YAML en
  lugar de los archivos. La misma receta y la misma semilla dan los mismos bytes en cualquier
  máquina.
- **Encaja en tus pruebas y en CI** - pytest, Playwright, Vitest, Docker y GitHub Actions, con
  códigos de salida y salida en JSON.
- **Archivos enormes o miles de pequeños** - un log de 20 GB o 10.000 archivos de distintos
  formatos y tamaños en una sola ejecución.
- **Reduce fotos** - por debajo del tamaño que indiques, o tan pequeñas como sea posible sin una
  diferencia visible. Los originales se quedan como están.
- **Revisa archivos que ya tienes** - encuentra duplicados, compara sumas de comprobación y mira
  si es seguro descomprimir un archivo.
- **Ventana o línea de comandos** - las dos crean los mismos archivos. La ventana habla 19 idiomas
  y copia el comando de lo que has configurado.
- **Comprueba y limpia después** - `tfg verify` nombra cada archivo que ha cambiado o falta, y
  `tfg cleanup` elimina los archivos que creó y nada más.
- **Sin conexión y gratis** - sin cuenta, sin telemetría, código abierto con licencia GPL-3.0.

![La ventana de escritorio de Testing Files Generator con la lista de formatos y los ajustes de PDF, después los presets size-boundaries y filename-handling escribiendo sus archivos en una carpeta abierta al lado, y la lista de herramientas](.github/tfg-in-work.gif)

![El botón Star en la parte superior de esta página, con un cursor que lo pulsa](.github/star-the-repo.gif)

## 🧭 Índice

Este README es también el manual. La versión corta está por encima de la línea y la referencia
completa, por debajo.

- [Qué puede hacer](#-qué-puede-hacer)
- [Instalación](#-instalación)
- [Inicio rápido](#-inicio-rápido)
- [Formatos que genera](#-formatos-que-genera)
- [Presets](#-presets)
- [El problema que resuelve](#-el-problema-que-resuelve)
- [Qué lo hace diferente](#-qué-lo-hace-diferente)
- [Referencia](#referencia)
  - [Comandos](#️-comandos)
  - [Recetas](#-recetas)
  - [Los formatos en detalle](#-los-formatos-en-detalle)
  - [El manifiesto](#-el-manifiesto)
  - [La ventana de escritorio](#️-la-ventana-de-escritorio)
  - [Asistentes de IA (MCP)](#-asistentes-de-ia-mcp)
  - [Uso en CI](#️-uso-en-ci)
  - [Preguntas](#-preguntas)
  - [En qué punto está](#-en-qué-punto-está)
  - [Todo lo que hay dentro de un archivo generado es inventado](#-todo-lo-que-hay-dentro-de-un-archivo-generado-es-inventado)
  - [Licencia](#-licencia)

## 📦 Instalación

**Descarga un binario.** Elige el archivo comprimido de tu sistema en la [página de
versiones](https://github.com/donislawdev/TestingFilesGenerator/releases), descomprímelo y ejecuta
el programa. `tfg` es la línea de comandos y `tfg-gui` es la ventana de escritorio. Las descargas
de Windows y macOS están firmadas, así que se inician sin el aviso de desarrollador desconocido.
Las de Linux no lo están, porque el escritorio de Linux no tiene un equivalente con el que
firmarlas.

**Con el instalador de Windows.** El `.msi` de la misma página instala la ventana y la línea de
comandos para todas las cuentas del equipo, pone `tfg` en el `PATH` y la ventana en el menú
Inicio. Pide permisos de administrador.

**Con winget o Chocolatey, en Windows.** La ventana y la línea de comandos son dos paquetes, así
que instala el que necesites o los dos:

| | la ventana, `tfg-gui` | la línea de comandos, `tfg` |
|---|---|---|
| winget | `winget install DonislawDev.TestingFilesGenerator` | `winget install DonislawDev.TestingFilesGenerator.CLI` |
| Chocolatey | `choco install testing-files-generator` | `choco install testing-files-generator-cli` |

Los dos catálogos revisan cada versión, así que una nueva puede tardar unos días en llegar allí.

**Con Docker.** La línea de comandos también existe como imagen para Linux, en x64 y Arm. Contiene
el programa del archivo de la versión publicada y nada más, y se ejecuta sin red:

```
docker run --rm --network none -v "${PWD}:/work" ghcr.io/donislawdev/tfg:1.0.0 generate --format pdf --size 1mb
```

Los archivos quedan en la carpeta actual. En Linux añade `--user "$(id -u):$(id -g)"`, para que la
imagen pueda escribir allí y los archivos sean tuyos. En Git Bash para Windows pon
`MSYS_NO_PATHCONV=1` delante de `docker`, porque si no Git Bash convierte `/work` en una ruta de
Windows y la carpeta no se monta. Si no hay ninguna carpeta montada, la ejecución termina con el
código de salida 5 en lugar de escribir archivos que desaparecerían con el contenedor.

**Con npm, para pruebas en Node.** El paquete
[testing-files-generator](npm/testing-files-generator/README.md) da a Playwright, Vitest y
`node:test` un conjunto de archivos generado y lo que el sistema bajo prueba debe hacer con cada
archivo, e instala para tu sistema el `tfg` de la misma versión:

```
npm install --save-dev testing-files-generator
npx tfg version
```

Existe para Windows y Linux en x64 y Arm, y para macOS en Apple Silicon.

**Con pip, para pruebas en Python.** El paquete
[testing-files-generator](python/testing-files-generator/README.md) da a pytest y unittest un
conjunto de archivos generado y lo que el sistema bajo prueba debe hacer con cada archivo, e
instala para tu sistema el `tfg` de la misma versión. pytest encuentra su plugin por sí solo:

```
pip install testing-files-generator
tfg version
```

Si no se encuentra `tfg`, la carpeta en la que pip pone los programas no está en tu `PATH`, y
`python -m testing_files_generator version` ejecuta el mismo tfg.

Existe para Windows y Linux en x64 y Arm, Alpine incluido, y para macOS en Apple Silicon. También
se instala con uv.

**Desde el código fuente.** Hace falta Go 1.27.5 o posterior, y nada más:

```
git clone https://github.com/donislawdev/TestingFilesGenerator
cd TestingFilesGenerator
go build -tags "$(cat .github/build-tags)" ./cmd/tfg
```

**La etiqueta de compilación no es opcional.** El codificador AVIF tiene una ruta en ensamblador
que lee más allá del final de un búfer y hace caer el proceso con algunos tamaños de imagen, y la
etiqueta la desactiva. Sin ella el programa no compila, y te lo dice. Los archivos que produce son
los mismos en ambos casos.

**En un equipo ARM**, como un Mac con Apple Silicon, añade
`-gcflags="$(cat .github/build-gcflags)"` al comando, igual que en las descargas. Sin eso, unos
pocos archivos JPEG XL difieren de los creados en otras máquinas.

Go no puede instalar el programa directamente desde la dirección de este repositorio, porque el
código lleva su propia copia de una biblioteca. Clónalo como se muestra arriba.

La ventana de escritorio es un segundo binario,
`go build -tags "$(cat .github/build-tags)" ./cmd/tfg-gui`. Dibuja con OpenGL y llega a él a
través de C, así que este sí necesita un compilador de C y se compila de forma nativa en cada
sistema. Sin compilador también se genera, pero al iniciarse dice que no lleva ninguna ventana
dentro y que todo está en la línea de comandos.

La ventana necesita OpenGL 2.1 para dibujar. En Windows, el archivo comprimido incluye un
renderizador por software para equipos cuyo controlador gráfico no lo ofrece - Mesa llvmpipe, en
una carpeta `opengl` junto a `tfg-gui.exe` - y la ventana lo usa por sí sola cuando el controlador
se niega: una máquina virtual sin aceleración 3D, un escritorio remoto, un servidor. Dibujada así
va más lenta, y lo dice en su pantalla Acerca de. En un equipo con controlador, la carpeta no se
toca si no lo pides: `tfg-gui --software-gl` carga el renderizador en cualquier equipo Windows, y
así puedes ver la ventana como se ve en uno sin controlador. Deja la carpeta junto al programa:
sin ella, y sin controlador, la ventana dice qué ha buscado en un cuadro de diálogo y en la salida
de error, y termina con el código 1. Linux tiene Mesa en el sistema y a macOS nunca le ha faltado
lo que necesita la biblioteca gráfica, así que allí no se incluye nada parecido, y la opción lo
dice y no cambia nada. La línea de comandos no necesita controlador gráfico y hace todo lo que
hace la ventana.

## 🚀 Inicio rápido

**1. Crea un archivo.** Un PNG de exactamente dos megabytes:

```
tfg generate --format png --size 2mb --out ./out
```

**2. Crea muchos archivos.** Diez mil archivos de log, cada uno de entre uno y ocho kilobytes, con
los tamaños sacados de la semilla, para que mañana salga el mismo conjunto. **Da a cada ejecución
su propia carpeta** - el manifiesto es el único registro de lo que escribió una ejecución, así que
la herramienta se niega a escribir otro encima:

```
tfg generate --format log --size-range 1kb-8kb --count 10000 --out ./logs
```

**3. Compruébalos y después elimínalos.**

```
tfg verify ./logs/manifest.json
tfg cleanup ./logs/manifest.json --yes
```

```
logs matches ./logs/manifest.json: 10000 files checked
```

**4. Crea marcadores de posición para una página.** Seis imágenes de 1200 por 630 que dicen de
`Hero 1` a `Hero 6`, cada una tan pequeña como puede ser:

```
tfg generate --format png --size smallest --count 6 --set content=placeholder --set width=1200 --set height=630 --set "text=Hero {index}" --out ./hero
```

**Los tamaños se cuentan de 1024 en 1024**, como en tu explorador de archivos, así que `2mb` son
2097152 bytes. También vale un simple número de bytes: `--size 2097152`.

## 📁 Formatos que genera

Cada uno es un **archivo real de ese formato** - se abre en el programa que le corresponde, con el
tamaño exacto que has pedido:

| grupo | formatos |
|---|---|
| 📄 **Documentos** | `pdf`, `docx` (Word), `xlsx` (Excel), `pptx` (PowerPoint), `rtf` (Rich Text Format) |
| 🖼️ **Imágenes** | `png`, `jpg`, `bmp`, `gif`, `ico`, `svg`, `tiff`, `webp`, `avif`, `jxl` |
| 🩻 **Imágenes médicas** | `dicom` (TC, RM, radiografía, ecografía e imágenes de una pantalla) - el paciente de cada archivo es inventado |
| 📝 **Texto y marcado** | `txt`, `md`, `csv`, `json`, `xml`, `html`, `log` |
| ⚙️ **Configuración** | `yaml`, `toml`, `ini`, `env` (las variables de un archivo `.env`) |
| 📜 **Scripts** | `ps1` (PowerShell) - cada script solo lee los pedidos escritos dentro de él y muestra un resumen, así que se puede ejecutar sin riesgo |
| 🗺️ **Mapas** | `geojson` (RFC 7946) |
| ✉️ **Correo** | `eml` (RFC 5322 con MIME, con archivos reales adjuntos) |
| 📅 **Calendarios y contactos** | `ics` (eventos y tareas de iCalendar), `vcf` (vCard 2.1, 3.0 y 4.0) |
| 💬 **Subtítulos** | `srt` |
| 🏦 **Archivos bancarios** | `mt940` (extractos de cuenta SWIFT MT940), `elixir0` (órdenes de pago polacas Elixir-0), `nacha` (pagos ACH de EE. UU.) - todos los bancos que aparecen son inventados, y aun así sus números pasan la comprobación que hacen los programas |
| 📊 **Tablas de datos** | `parquet` (Apache Parquet) |
| 🧬 **Lecturas de secuenciación** | `fastq` |
| 📡 **Telemetría** | `otlp` (trazas, registros y métricas de OpenTelemetry como OTLP JSON) |
| 📤 **Cuerpos de petición** | `multipart` (un formulario de subida con archivos reales dentro, tal como lo envía un navegador), `json-base64` (un archivo real en base64 dentro de JSON) - el archivo es el cuerpo entero de la petición, así que su tamaño es el que cuenta el límite de un servidor |
| 🗜️ **Archivos comprimidos** | `zip`, `targz` (`.tar.gz`) |
| 🔊 **Audio** | `wav` |
| 🎞️ **Vídeo** | `webm`, `mp4` (los dos con AV1, sin sonido) |

Lo próximo: `7z`, `mp3`.

La mayoría tiene ajustes propios - las dimensiones de una imagen, la calidad JPEG, el número de
páginas de un PDF, las filas y columnas de una hoja de cálculo, lo que va dentro de un archivo
comprimido. Consulta [los ajustes de cada formato](#ajustes-de-cada-formato).

## 🧪 Presets

Un preset es un conjunto de archivos ya preparado que responde a una pregunta habitual en las
pruebas, para que no tengas que diseñar el conjunto tú. Cada archivo dice para qué sirve, y el
manifiesto dice cómo debe reaccionar tu sistema:

| preset | la pregunta que responde |
|---|---|
| `empty-and-minimal` | ¿Pasa un archivo válido y tan pequeño como permite el formato? |
| `filename-handling` | ¿Mi sistema guardará, mostrará y devolverá un nombre de archivo que no esperaba? |
| `pdf-intake` | ¿Mi sistema gestiona los PDF que la gente envía de verdad? |
| `picture-sizes` | ¿Acepta mi sistema imágenes en los tamaños que usan las pantallas y las plataformas? |
| `server-limits` | ¿Rechaza mi servidor una petición en cuanto supera su límite, y cuenta también el formulario que rodea al archivo? |
| `size-boundaries` | ¿Se aplica un límite de tamaño exactamente donde se declara? |
| `tabular-import` | ¿Sobrevive mi importación de tablas a lo que exportan las herramientas reales? |
| `text-encoding` | ¿Sabe mi lector en qué codificación está un archivo, o lo adivina? |
| `upload-validation` | ¿Mi formulario de subida acepta lo que debe y rechaza el resto? |

```
tfg preset show size-boundaries
tfg generate --preset size-boundaries --limit 10mb --out ./limits
```

`show` te dice cuánto ocuparía el conjunto antes de crearlo, y avisa claramente cuando un número
es un valor nuestro de ejemplo y no un límite tuyo. Por debajo, los presets son recetas normales -
`tfg preset eject size-boundaries` muestra la receta y a partir de ahí la editas. La pantalla
Presets de la ventana ofrece los mismos.

## 🤔 El problema que resuelve

Estás probando un programa que acepta archivos de la gente. Tarde o temprano necesitas:

- un PDF de **exactamente** 10 MB, para saber si el límite de subida es real
- los tres archivos alrededor de ese límite, para detectar errores por un solo byte
- 10.000 archivos de log, para ver qué hace el proceso nocturno cuando la carpeta es grande
- un ZIP que de verdad contiene 200 documentos, no un archivo vacío con la extensión correcta
- un archivo de 4 GB, sin guardar un archivo de 4 GB en tu repositorio
- los **mismos** fixtures en tu portátil y en el servidor de compilación, byte a byte

Crear a mano un archivo así es fácil. Lo pesado es crearlos una y otra vez, con tamaños exactos y
en formatos que de verdad se abren en programas reales - y esa es la parte que esto sustituye.

**Para quién es:** ingenieros de QA, automatización de pruebas y cualquiera cuyo código tenga
detrás un formulario de subida, una importación, un parser o una cuota de almacenamiento.

## ⭐ Qué lo hace diferente

Otros generadores se quedan en los bytes. Te entregan una carpeta, y sigues siendo tú quien decide
qué debe demostrar cada archivo.

Este responde a la pregunta que tu prueba hace en realidad: **¿qué debe pasar cuando llega este
archivo?**

Cada ejecución escribe un `manifest.json` junto a los archivos - una lista sencilla de todo lo que
ha producido y, para cada entrada, lo que se espera de ella. Supón que tu punto de subida admite 1
MB. Pide los tres archivos que están justo en ese límite:

```
tfg generate --preset size-boundaries --limit 1mb --spread 1B --format pdf --out ./edges
```

| archivo | bytes | tu sistema debe | porque |
|---|---|---|---|
| `1mb_under_1b.pdf` | 1048575 | **aceptarlo** | está dentro del límite |
| `1mb_at_limit.pdf` | 1048576 | **aceptarlo** | el propio límite está permitido |
| `1mb_over_1b.pdf` | 1048577 | **rechazarlo** | `size_limit` |

Tres archivos, tres respuestas distintas, en una forma que una máquina puede leer. Tu prueba lee
el manifiesto y tú no tienes que escribir las comprobaciones a mano:

```python
import json
import os

directory = "edges"
manifest = json.load(open(os.path.join(directory, "manifest.json")))

for entry in manifest["files"]:
    response = upload(os.path.join(directory, entry["path"]))
    outcome = entry["expected"]["outcome"]
    if outcome == "accept":
        assert response.ok, entry["path"]
    elif outcome == "reject":
        assert not response.ok, entry["path"]
```

Una ejecución a partir de un preset también escribe `manifest.instructions.md` - los mismos datos
para que los lea una persona: cada archivo, qué debe hacer tu sistema con él y por qué está en el
conjunto.

Y donde la respuesta correcta depende de verdad de tus propias reglas, el manifiesto dice
`unspecified` en lugar de inventarse una. Un generador que adivina produce fallos falsos, y un
conjunto de pruebas que da falsas alarmas se acaba desactivando.

---

# Referencia

Todo lo que hace la herramienta, en un solo sitio.

## 🎛️ Comandos

```
tfg generate    produce files, from a recipe or from flags
tfg validate    check a recipe and write nothing
tfg verify      check a folder against a manifest
tfg cleanup     remove the files a manifest lists
tfg recipe fmt  print a recipe in its settled shape
tfg preset      build a set of files from a named test question
tfg formats     list the formats this build supports
tfg damage      list the ways this build can break a file on purpose
tfg tool        small things to do with files you already have
tfg mcp         let an AI assistant plan and make files
tfg version     print the tool version
tfg license     print the licence and what it means for generated files
```

### `tfg generate`

```
tfg generate <recipe.yaml> [flags]      settings come from the file
tfg generate --format txt --size 1mb    settings come from the flags
```

| opción | qué hace |
|---|---|
| `--format <id>` | formato de los archivos, por ejemplo `txt` |
| `--size <size>` | tamaño exacto de cada archivo, como `10mb` o un simple número de bytes. `smallest` hace cada imagen tan pequeña como puede ser con el `width` y el `height` que indiques |
| `--size-range <a-b>` | un tamaño sacado de un rango para cada archivo, como `1kb-8kb`. Sale de la semilla |
| `--boundary <size>` | tres archivos alrededor de un límite: un byte por debajo, el límite, un byte por encima |
| `--count <n>` | cuántos archivos producir. Por defecto `1` |
| `--id <name>` | id del lote. El contenido de sus archivos sale de él y de la semilla, así que otro id da otros archivos. Por defecto `files` |
| `--name <template>` | plantilla de nombre, por ejemplo `invoice_{index:04}.txt` |
| `--send-as <name>` | el nombre con el que entregar el archivo a tu sistema, cuando es uno que ningún disco guarda, como `../climbed_out.jpg`. El archivo conserva su propio nombre y el manifiesto lleva este |
| `--out <dir>` | carpeta en la que escribir. Por defecto `.` |
| `--number-if-taken` | cuando `--out` ya contiene una ejecución anterior, añade esta a su lado: cada nombre de la ejecución, también el de su manifiesto, recibe un número como `-2`, y nada de lo que ya estaba cambia. Sin esta opción, una ejecución así se rechaza con el código `5`. Un nombre que con el número resulte demasiado largo para un archivo se rechaza con el mismo código |
| `--replace-last-run` | cuando `--out` ya contiene una ejecución, elimina primero los archivos de la más reciente y da sus nombres a esta, así que el mismo comando vuelve a dar los mismos nombres. Solo se eliminan los archivos que creó esa ejecución y que nadie ha cambiado desde entonces. Si alguno se cambió, o el sistema no deja eliminarlo porque está abierto en otro programa, no se elimina nada y la ejecución se rechaza con el código `5`. En una carpeta sin una ejecución anterior no hace nada |
| `--seed <n>` | el número del que sale cada byte de la ejecución. La misma semilla da los mismos archivos |
| `--set <k>=<v>` | un ajuste del formato, se puede repetir: `--set width=1920 --set height=1080` |
| `--damage <name>` | rompe los archivos a propósito, se puede repetir y se aplica en orden. Ejecuta `tfg damage` para ver la lista |
| `--expected <outcome>` | `accept`, `reject`, `sanitize` o `unspecified` |
| `--expected-reason <r>` | por qué se espera ese resultado, de la lista cerrada de más abajo |
| `--preset <id>` | crea el conjunto que pide una pregunta de prueba con nombre |
| `--clean` | desactiva la etiqueta que describe el archivo y se escribe dentro de cada uno |
| `--dry-run` | cuenta y muestra, no escribe nada |
| `--json` | escribe el manifiesto en la salida estándar |
| `--memory <m>` | cuánta memoria puede usar la ejecución: `auto` (el valor por defecto, la mitad de la que este equipo da al programa), un tamaño como `8gb`, u `off` para no poner límite. Las imágenes esperan a que haya sitio en lugar de estar todas en memoria a la vez, y un plan mayor que esto se rechaza antes de escribir nada. Cuando una ejecución se acerca a esta cantidad, el programa libera memoria más a menudo, y eso la hace más lenta. Una ejecución que necesita más memoria la recibe de todos modos. Con `auto`, un plan de hasta 2,0 GB nunca se rechaza. También en `validate` y `preset show` |

### `tfg validate`

```
tfg validate <recipe.yaml> [--json] [--memory <m>]
```

Comprueba una receta y no escribe nada. Informa de **todos** los problemas a la vez y no solo del
primero, y cada uno nombra el ajuste al que se refiere. Muestra un hash de la receta en su forma
normalizada - el mismo hash que va al manifiesto.

### `tfg verify`

```
tfg verify <manifest.json> [--against <dir>] [--json]
```

Informa de los archivos que faltan, de los que nadie pidió y de aquellos cuyo contenido ha
cambiado. `--against` elige otra carpeta - por defecto comprueba la que contiene el manifiesto.

### `tfg cleanup`

```
tfg cleanup <manifest.json> [--yes] [--force] [--with-manifest] [--against <dir>] [--json]
```

Elimina lo que enumera el manifiesto y **nada más**. Sin `--yes` no borra nada y muestra lo que
eliminaría. Un archivo cuyo contenido ha cambiado desde que se escribió se deja como está y se
notifica, porque puede no ser nuestro - `--force` elimina también esos. `--with-manifest` elimina
además el manifiesto y las instrucciones que están a su lado, una vez que ya no queda ningún
archivo de su lista. La lista que se muestra sin `--yes` también los nombra.

### `tfg recipe fmt`

```
tfg recipe fmt <recipe.yaml> [-w] [--check]
```

Muestra una receta en su forma normalizada, con los comentarios intactos. `-w` la escribe de
vuelta en el archivo, y `--check` no muestra nada y termina con el código `3` cuando la forma no
es la normalizada - útil en un hook de pre-commit. No dice nada sobre si la receta es **válida**,
para eso está `tfg validate`.

### `tfg preset`

```
tfg preset list [--json]              what this build offers
tfg preset show <id> [--json]         what it takes and what it would produce
tfg preset eject <id> -o my.yaml      the recipe it stands for, to edit
```

`-o` escribe la receta byte a byte como se mostraría en pantalla, y rechaza un archivo que ya
existe. `tfg preset eject <id> > my.yaml` hace lo mismo en cmd, bash y PowerShell 7. Windows
PowerShell 5.1 la guarda en UTF-16, que `tfg` se niega a leer, así que ahí usa `-o`.

### `tfg formats`

```
tfg formats [--json]     every format, with fidelity, determinism and smallest size
tfg formats <id>         what a single format accepts
```

### `tfg tool`

```
tfg tool list [--json]                          the tools this build has
tfg tool show <id> [--json]                     what one tool works on and takes
tfg tool checksum <file> [--algorithm sha256] [--expected <checksum>] [--json]
tfg tool checksum-write <folder> [--algorithm sha256] [--json]
tfg tool checksum-check <checksum_file> [--json]
tfg tool archive-scan <archive> [--unpacked_limit <size>] [--json]
tfg tool duplicates <folders>... [--kind all] [--at_least <size>] [--hidden skip] [--json]
tfg tool photo-fit <photos>... [--limit <size>] [--longest_side <px>] [--save_as same] [--json]
tfg tool api-requests <manifest> --url <address> [--target curl] [--method POST] [--json]
tfg tool api-judge <manifest> <results> [--json]
```

Pequeñas utilidades para archivos que ya tienes, junto al generador. Cada herramienta está también
en la pestaña Herramientas de la ventana, con los mismos ajustes. La primera calcula la suma de
comprobación de un archivo - md5, sha1, sha256, sha512 o crc32, sha256 si no pides otra - y la
compara con la que te han dado, y reconoce el algoritmo por su longitud. Una suma que no coincide
termina con el código 7, igual que `tfg verify`. crc32 es la que usan ZIP y PNG, no la que muestra
`cksum`.

`checksum-write` escribe la suma de comprobación de cada archivo de una carpeta en SHA256SUMS,
junto a ellos, con los mismos bytes que escribe `sha256sum`, y nunca encima de uno que ya existe.
`checksum-check` comprueba cada archivo que enumera un archivo de sumas, en la carpeta en la que
está ese archivo. Los archivos que no enumera no se miran, igual que con `sha256sum -c`, y una
ruta que sale de esa carpeta se rechaza en lugar de leerse.

`archive-scan` mira dentro de un archivo ZIP, TAR, TAR.GZ o gzip sin descomprimirlo y dice si es
seguro hacerlo: ninguna entrada que se escriba fuera de la carpeta, ningún enlace, ningún
dispositivo, ningún par de nombres que acaben en el mismo archivo, ningún nombre que un sistema no
pueda escribir, nada hecho para explotar y nada dañado. Las trampas conocidas como zip slip y zip
bomb están entre ellas. Los archivos comprimidos que hay dentro - un ZIP en un ZIP, un JAR en un
WAR, un DOCX en un TAR - se leen igual, en memoria, hasta 16 niveles, y una trampa en uno de ellos
es una trampa en el conjunto: un programa que descomprime todo lo que hay dentro descomprime
también esos. Un archivo interior de más de 256 MB, o mayor que lo que queda de esa cantidad
mientras se mantienen en memoria los que lo rodean, o de un tipo que esta herramienta no lee, se
indica como no comprobado. `--unpacked_limit 500mb` avisa además de un archivo que al
descomprimirse ocupa más que eso, contando los que lleva dentro. Si es seguro termina con el
código 0, y si encuentra algo, con el 7. El informe enumera 100 hallazgos de cada clase y cuenta
el resto, y lo que la herramienta guarda en memoria tiene un tope, contenga lo que contenga el
archivo.

`duplicates` recorre carpetas y muestra los archivos cuyo contenido es exactamente el mismo, se
llamen como se llamen, con el espacio que ocupan sus copias. Una carpeta entera que está dos veces
ocupa una sola fila. Solo lee, así que eliminar copias depende de ti. Los archivos ocultos, los
enlaces, los archivos vacíos y los que solo están en la nube se omiten y se cuentan. Un archivo
que no se puede leer se nombra, y entonces la ejecución termina con el código de salida 8.
`--kind pictures` mira solo imágenes, y `--at_least 1mb` muestra solo las copias que ocupan un
espacio que merece la pena. En un Mac, una copia hecha en Finder puede compartir su espacio con el
original, así que eliminarla puede liberar menos de lo que dice la tabla.

`photo-fit` escribe una copia más pequeña de cada foto, y las fotos se quedan como están. La copia
de `holiday.jpg` es `holiday-smaller.jpg`, a su lado, y las copias de una carpeta entera van a
`smaller` dentro de esa carpeta. Un nombre ocupado recibe un número, como `smaller-2`. Sin
ajustes, cada copia es tan pequeña como puede ser sin una diferencia que se vea. `--limit 2mb`
mantiene cada copia por debajo de un tamaño, para un formulario o un buzón que rechaza las
mayores, y `--longest_side 1920` deja su lado más largo en ese número de píxeles. Lee JPG, PNG,
WebP, AVIF, JPEG XL, TIFF, BMP y GIF, y escribe JPG, PNG, AVIF o JPEG XL, según `--save_as`. Las
copias no llevan ubicación, fecha ni cámara. Las fotos HEIC, RAW de cámara y HDR, y los archivos
con más de una imagen, se rechazan con una indicación de qué hacer en su lugar. Una foto que no se
puede leer se nombra, y entonces la ejecución termina con el código de salida 8. Nada sale de tu
equipo.

`api-requests` escribe las peticiones que envían a tu API los archivos que enumera un manifiesto,
para curl, Postman, Bruno, k6 o JMeter. No envía nada por sí misma, y la dirección solo va a lo
que escribe: un archivo o, para Bruno, una carpeta con un archivo por petición. Muestra el comando
que las ejecuta. Un archivo que ya no está en el disco, o que la herramienta elegida no puede
enviar, se omite y se nombra.

Con `--method POST`, el valor por defecto, cada archivo va en el campo de formulario `file` con el
nombre que le da el manifiesto, y `--field` indica otro campo. Con `--method PUT` el archivo solo
es el cuerpo. Los archivos de los formatos `multipart` y `json-base64` ya son cuerpos de petición
enteros, así que se envían tal cual con cualquiera de los dos métodos.

Un estado 2xx cuenta como archivo aceptado, y 400, 413, 415 o 422 como archivo rechazado.
Cámbialos con `--accept` y `--reject`. 401, 403, 404, 429 y 5xx son fallos con su causa indicada,
porque no dicen nada sobre el archivo. Un archivo cuya respuesta el manifiesto deja a las reglas
de tu aplicación se envía sin comprobación y aparece como no juzgado.

Con `--auth bearer` las peticiones leen un token de la variable de entorno `TFG_API_TOKEN` cuando
se ejecutan, y el token nunca se escribe en lo que produce esta herramienta. Newman y Bruno lo
reciben en su propia línea de comandos, como `--env-var TFG_API_TOKEN=<token>`.

Postman, Bruno, k6 y JMeter comprueban cada respuesta en su propio informe. Con curl y k6, guarda
lo que muestran y pásalo a `api-judge`, con los mismos `--accept` y `--reject`. Termina con el
código 7 cuando un archivo no ha recibido la respuesta que espera el manifiesto.

### `tfg damage`

```
tfg damage [--json]      every damage, with the smallest file it takes and its settings
tfg damage <id>          what one damage does to the bytes, what it takes, and where the
                         outcome depends on your system
```

Un archivo dañado sale con **exactamente** el tamaño que pediste. Esa es la tercera pregunta que
hace un validador de subidas - si se abre - y hasta que llegaron los daños, todos los archivos que
escribía esta herramienta estaban bien formados por definición. Tres daños funcionan con cualquier
formato:

| daño | qué hace |
|---|---|
| `zero-head` | sobrescribe los primeros bytes con ceros (`bytes`, 8 si no indicas otra cosa) |
| `truncate` | corta el final, como deja un archivo una subida interrumpida (`missing`, el porcentaje del archivo entero que falta, 50 si no indicas otra cosa) |
| `append-junk` | escribe bytes aleatorios después del final (`bytes`, 64 si no indicas otra cosa) |

Otros cinco rompen una parte de la estructura de un PDF y no cambian nada más, así que el archivo
conserva su tamaño y todos los demás bytes:

| daño | qué hace |
|---|---|
| `pdf-xref-offsets` | desplaza un byte cada entrada de la tabla de referencias cruzadas |
| `pdf-startxref` | hace que la línea startxref apunte al principio del archivo, donde no hay ninguna tabla |
| `pdf-eof-marker` | cambia el `%%EOF` final por `%%EOX` |
| `pdf-stream-length` | hace que la longitud que declara el primer stream sea incorrecta |
| `pdf-missing-pages` | hace que el catálogo apunte a un árbol de páginas que el archivo no tiene |

Solo funcionan con archivos PDF. `tfg damage` muestra `Only for: pdf` debajo de cada uno y
`tfg damage --json` lleva `formats`. Una ejecución que pide uno de ellos en otro formato se
rechaza antes de escribir nada, con el código de salida 4 cuando el daño viene de `--damage` y 3
cuando viene de una receta. La lista de daños de la ventana solo muestra los que admite el formato
elegido. Los lectores de PDF reconstruyen una tabla de referencias cruzadas rota y leen un archivo
sin `%%EOF`, así que para los cuatro primeros el manifiesto dice que el resultado depende de tu
sistema. Ningún lector acepta un PDF sin páginas, así que para `pdf-missing-pages` se espera un
rechazo.

Cuando el daño incumple las reglas del formato, el manifiesto anota que se espera que el archivo
sea rechazado, con certeza. Donde los lectores no coinciden - un texto cortado sigue siendo texto,
y la mayoría de los visores se salta los bytes después del final de un PNG - dice que el resultado
es `unspecified` y depende de tu sistema, ofrece las dos respuestas en `policy_options` y explica
el motivo en `detail`. `tfg damage <id>` enumera esos formatos, y `tfg damage --json` los lleva
como `policy_dependent`. Una entrada con `settings` vale solo para archivos creados con esos
valores, y una con `damage_settings` solo para esos valores del propio daño: los programas no
miran los cuatro primeros bytes de un archivo Parquet, así que `zero-head:bytes=4` depende de tu
sistema y con más ceros siempre se rechaza.

Úsalos con `tfg generate --damage <id>`, que se puede repetir y se aplica en el orden indicado, o
con la clave `damage` de un lote en una receta:

```
tfg generate --format png --size 20kb --count 10 --damage zero-head:bytes=16 --out ./zero-head-16
tfg generate --format zip --size 5mb --damage truncate:missing=30 --out ./cut
```

En una receta, un daño es su nombre, o su nombre en `type` con sus ajustes al lado:

```yaml
targets:
  - id: cut
    format: zip
    size: 5mb
    damage:
      - type: truncate
        missing: 30
```

Un archivo dañado nombra su daño en la etiqueta, junto al tamaño que tiene en el disco:
`tfg - txt - 10485760 B - damage truncate:missing=50 - seed c2a547b2`. Así, dos textos cortados en
proporciones distintas se distinguen por la primera línea, aunque el texto que sigue sea el mismo.
Una imagen o un vídeo dibuja su etiqueta sin el tamaño,
`tfg - png - damage zero-head:bytes=16 - seed c2a547b2`, así que una imagen de un ancho y un alto
dados es la misma imagen con cualquier tamaño que pidas. Una lista larga de daños nombra los
primeros y cuántos más hay, y el manifiesto los enumera todos. La etiqueta se sigue escribiendo
antes del daño, así que el daño puede sobrescribirla, y el manifiesto no promete que esté ahí.

`truncate` quita el mismo porcentaje del contenido que del archivo: `missing=50` deja más o menos
la mitad superior de la imagen de un PNG, la mitad del sonido de un WAV o la mitad de las líneas
de un texto, igual que una subida interrumpida. Un archivo de unos pocos kilobytes cortado un 1% o
un 2% puede perder menos contenido que eso, o nada si el corte cae en lo que el formato pone
después del contenido, como la lista de archivos de un ZIP. El manifiesto dice dónde cayó cada
corte: la entrada `truncate` lleva `cut`, con `in` (`content`, `padding`, `structure` o `end`) y
`content_kept_bytes`, y también `content_bytes`, la longitud del contenido del archivo entero,
donde se conoce. Un corte en el relleno recibe además la nota `cut_in_padding`.

El archivo más pequeño al que se puede aplicar un daño depende de sus ajustes, así que la columna
está medida con los valores por defecto. Si pides menos, la ejecución se rechaza antes de escribir
nada y te indica un tamaño que funcionaría. Un ajuste fuera de lo que admite el daño, como
`truncate:missing=95`, también se rechaza antes de escribir nada, y la ejecución termina con el
código 2.

También se rechaza pedir `--expected accept` junto a un daño que incumple las reglas del formato,
porque nada que las siga acepta ese archivo. Donde el resultado depende de tu sistema, `accept`
está permitido y deja anotada tu regla. Escribe `sanitize` si el sistema bajo prueba debe reparar
el archivo, o `unspecified` si esa es justo tu pregunta - ambos, y `reject`, funcionan como
siempre. `truncate` puesto después de `append-junk` se rechaza, porque cortaría los bytes
añadidos, y también un daño que cambia la longitud de un archivo comprimido cuyo tamaño sale de lo
que contiene. Un daño de PDF en la misma lista que `truncate` o `zero-head` se rechaza por el
mismo motivo: cualquiera de los dos podría cortar o sobrescribir la parte que rompe. Lo mismo pasa
con un daño de PDF que aparece dos veces, porque el segundo puede devolver a su sitio los bytes
que rompió el primero.

## 📜 Recetas

Una receta es un archivo YAML que describe una ejecución entera. Súbela al repositorio junto a tus
pruebas y los fixtures dejan de ser binarios en él:

```yaml
# fixtures.yaml
version: 1
seed: 7741

defaults:
  label: true

targets:
  - id: invoices
    format: pdf
    count: 25
    size: 300kb
    name: invoice_{index:04}.pdf
    properties:
      pages: 3
      page_size: a4
    expected: accept

  - id: over_the_limit
    format: png
    count: 2
    size: 12mb
    expected:
      outcome: reject
      reason: size_limit

  - id: bundle
    format: zip
    contains:
      - format: txt
        count: 200
        size: 4kb

output:
  dir: ./fixtures
  manifest: manifest.json
```

```
tfg validate fixtures.yaml
tfg generate fixtures.yaml
```

### Claves de nivel superior

| clave | significado |
|---|---|
| `version` | versión del esquema de la receta. `1` |
| `seed` | la semilla, el número que hace repetible una ejecución. Misma semilla, mismos bytes |
| `defaults.label` | escribe dentro de cada archivo la etiqueta que lo describe. Por defecto `true` |
| `targets` | la lista de lotes que hay que producir. Ver más abajo |
| `extends` | un preset sobre el que construir, como `preset:size-boundaries`. Sus archivos van primero y tus `targets` se añaden después. Consulta [Partir de un preset](#partir-de-un-preset) |
| `with` | los parámetros del preset, escritos como en las opciones: `limit: 5mb`, `spread: 1B,1kb,1mb`, `format: png`. El que falte toma su valor por defecto, y el manifiesto lo dice |
| `output.dir` | adónde van los archivos y el manifiesto. Una ruta relativa se lee desde la carpeta en la que ejecutas el comando, no desde la de la receta |
| `output.manifest` | nombre del archivo de manifiesto. Por defecto `manifest.json` |

Así que una receta guardada en `recipes/` con `dir: out` escribe en `out` junto a ti, no junto a
la receta. Indica una ruta absoluta, o `--out`, cuando quieras que sea fija.

### Claves de cada lote

| clave | significado |
|---|---|
| `id` | da nombre al lote, y de él se derivan sus semillas |
| `format` | uno de los formatos de más abajo |
| `count` | cuántos archivos. Por defecto `1` |
| `size` | tamaño exacto de cada archivo, o `smallest` para una imagen con su `width` y su `height` indicados |
| `size-range` | un tamaño sacado de un rango para cada archivo, como `1kb-8kb` |
| `boundary` | tres archivos alrededor de un límite: por debajo, justo en él, por encima |
| `contains` | para archivos comprimidos: entradas con `format`, `count` y `size` |
| `name` | plantilla de nombre, como `invoice_{index:04}.pdf` |
| `send-as` | el nombre con el que entregar estos archivos a tu sistema, cuando es uno que ningún disco guarda, como `../climbed_out.jpg` |
| `label` | sustituye a `defaults.label` para este lote |
| `damage` | rompe los archivos a propósito, una lista que se aplica en orden. Consulta [`tfg damage`](#tfg-damage) |
| `group` | una etiqueta que pasa al manifiesto, para agrupar en los informes |
| `purpose` | para qué son los archivos, con tus propias palabras. Va al manifiesto y a las instrucciones que se escriben a su lado |
| `properties` | los ajustes propios del formato. Ver la tabla de más abajo |
| `expected` | qué debe hacer tu sistema con estos archivos |

**Cada lote necesita exactamente uno de estos: `size`, `size-range`, `boundary` o `contains`.**
Dos a la vez son un error, y ninguno también.

### Declarar lo que se espera

Forma corta, cuando basta con el resultado:

```yaml
expected: accept
```

Forma larga, cuando importa el motivo:

```yaml
expected:
  outcome: reject
  reason: size_limit
```

**Resultados:** `accept`, `reject`, `sanitize`, `unspecified`.

**Los motivos** son una lista cerrada, para que un informe pueda agrupar por ellos:

`content_malformed`, `count_limit`, `dimensions_limit`, `duplicate`,
`encoding_invalid`, `extension_rule`, `filename_invalid`, `filename_too_long`,
`filename_traversal`, `malware_signature`, `mime_mismatch`, `nesting_depth`,
`none`, `size_limit`, `size_zero`.

Un motivo nombra **la regla en juego**, no el veredicto. Por eso el mismo motivo puede acompañar a
cualquiera de los dos resultados - un archivo un byte por debajo de un límite es `accept`, y la
regla de la que trata sigue siendo `size_limit`.

### Partir de un preset

Una receta puede partir del conjunto de un preset y añadir sus propios archivos:

```yaml
version: 1
seed: 7
extends: preset:size-boundaries
with:
  limit: 5mb
  format: png
targets:
  - id: our-legacy-format
    format: tiff
    count: 1
    size: 3mb
```

Es la misma ejecución que `tfg preset eject size-boundaries --limit 5mb --format png` con el lote
adicional escrito debajo, byte a byte. El archivo es más corto, dice a qué pregunta responde el
conjunto, y el manifiesto anota el preset en `run.preset`, con los parámetros que no has indicado
marcados como `defaulted`. Un lote cuyo `id` ya usa el preset se rechaza, nunca se sustituye en
silencio. Una receta con `extends` y sin `targets` propios es válida, y así es como se sube a un
repositorio la ejecución de un preset. `--limit` y las demás opciones de preset no se aplican
junto a un archivo de receta, y su sitio es la clave `with` de la receta.

### Todavía no disponible

Estas claves se reconocen y **se rechazan con un mensaje que lo dice**, nunca se ignoran en
silencio: `policy`, `engine`, `defaults.fill`, `fill` en un lote, `output.split_threshold`.
`extends` nombra un preset y de momento nada más, así que una receta no puede partir de otro
archivo.

## 📁 Los formatos en detalle

Los formatos están enumerados cerca del principio de este archivo. Cada uno se produce con un
tamaño exacto y se comprueba con lectores independientes antes de publicarse - un PNG se abre y se
comparan sus píxeles, un DOCX se lee con tres bibliotecas distintas, un archivo comprimido se
extrae.

```
tfg formats           # every format, with fidelity, determinism and smallest size
tfg formats png       # what a single format accepts
```

### Ajustes de cada formato

Indícalos con `--set key=value` en la línea de comandos, o en `properties:` en una receta.
`tfg formats <id>` muestra el rango o la lista de valores que admite cada uno:

| formato | ajustes |
|---|---|
| `pdf` | `pages`, `page_size`, `orientation`, `rotate`, `pdf_version`, `compression`, el contenido de las páginas `content`, `blank_pages` e `images`, los formularios y enlaces `form_fields`, `bookmarks`, `links`, los archivos adjuntos `attachments`, `attachment_format`, `attachment_size`, el bloqueo `encryption`, `password`, `owner_password`, `permissions`, y las propiedades del documento `title`, `author`, `subject`, `keywords`, `creator`, `producer`, `created`, `modified` |
| `png` | `width`, `height`, `content`, `text`, `background`, `foreground`, `guides` |
| `bmp`, `tiff`, `webp` | `width`, `height` |
| `gif` | `width`, `height`, `frames` |
| `jpg` | `width`, `height`, `quality`, `content`, `text`, `background`, `foreground`, `guides` |
| `avif`, `jxl` | `width`, `height`, `quality` |
| `ico` | `width`, `height`, `embed` |
| `wav` | `sample_rate`, `bit_depth`, `channels`, `content` |
| `webm`, `mp4` | `width`, `height`, `duration`, `change_interval`, `frame_rate`, `keyframe_interval`, `quality` |
| `zip` | `entries`, `entry_format`, `entry_size`, `compression`, `depth`, `directory_entries`, `password`, `encryption` |
| `targz` | `entries`, `entry_format`, `entry_size`, `compression`, `depth`, `directory_entries`, `entry_mode`, `entry_owner` |
| `docx` | `paragraphs` |
| `xlsx` | `rows`, `columns` |
| `pptx` | `slides` |
| `rtf` | `characters`, `text_encoding`, `elements`, `nesting`, `links`, `inline`, `inline_format`, `inline_size`, `picture_data` |
| `csv` | `delimiter`, `line_ending`, `header`, `quote_style`, `columns` |
| `log` | `entry_format`, `timestamps`, `rate`, `methods`, `status_mix`, `level_mix`, `ip_version`, `line_ending` |
| `txt`, `md`, `xml` | `encoding`, `bom` |
| `json` | `formatting` |
| `geojson` | `geometry`, `formatting`, `precision`, `altitude`, `vertices`, `holes`, `winding`, `antimeridian`, `unlocated`, `ids`, `bbox` |
| `multipart` | `files`, `file_format`, `file_size`, `field`, `filename_style`, `part_type`, `line_endings` |
| `json-base64` | `file_encoding`, `file_format`, `field`, `name_field`, `type_field` |
| `otlp` | `signal`, `formatting`, `batch`, `start`, `rate`, `depth`, `status_mix`, `level_mix`, `trace_context`, `metric_kind`, `temporality`, `exemplars`, `interval`, `id_encoding`, `enum_encoding`, `key_case`, `large_numbers`, `bom`, `time_order`, `end_before_start`, `empty_envelope`, `body`, `non_finite` |
| `eml` | `body`, `layout`, `text_encoding`, `charset`, `headers`, `recipients`, `line_endings`, `attachments`, `attachment_format`, `attachment_size`, `filename_style`, `message_depth`, `inline`, `inline_format`, `inline_size` |
| `svg` | `width`, `height`, `content`, `text`, `background`, `foreground`, `guides` |
| `html` | `structure`, `nesting`, `characters`, `elements`, `links`, `bom`, `formatting`, `styles`, `inline`, `inline_format`, `inline_size` |
| `ini` | `assignment`, `comments`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `env` | `quote_style`, `export`, `letters`, `line_ending`, `bom`, `pitfall` |
| `ics` | `component`, `times`, `recurrence`, `attendees`, `alarm`, `letters`, `line_ending`, `pitfall` |
| `vcf` | `version`, `phones`, `photo`, `letters`, `line_ending`, `pitfall` |
| `srt` | `cue_lines`, `tags`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `fastq` | `read_length`, `layout`, `quality_scores`, `read_names`, `trimmed`, `unknown_bases`, `line_ending`, `pitfall` |
| `mt940` | `details`, `envelope`, `currency`, `statement_entries`, `line_ending`, `code_page`, `pitfall` |
| `elixir0` | `orders`, `payment_date`, `line_ending`, `code_page`, `pitfall` |
| `nacha` | `sec_code`, `direction`, `addenda`, `batch_entries`, `payment_date`, `line_ending`, `pitfall` |
| `parquet` | `compression`, `group_rows`, `nulls`, `timestamp_type`, `dictionary`, `letters`, `pitfall` |
| `ps1` | `interaction`, `exit_code`, `run_seconds`, `streams`, `requires`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `dicom` | `modality`, `transfer_syntax`, `width`, `height`, `frames`, `study`, `patient`, `letters`, `pitfall` |
| `yaml`, `toml` | ninguno en esta versión - el documento tiene una forma fija, y lo único que se puede pedir es un tamaño |

```
tfg generate --format jpg --size 500kb --set width=1920 --set height=1080 --set quality=85 --out ./photos
```

**Pide un tamaño que un formato no puede alcanzar y obtendrás un error, nunca un archivo de otro
tamaño.** El mensaje nombra el formato, lo más pequeño que puede ser, el motivo de ese mínimo y
qué hacer en su lugar. `tfg formats` enumera todos los mínimos.

**Un archivo comprimido o un PDF con contraseña es un fixture, no una protección.** `password` y
`encryption` producen un archivo que los lectores reales abren con contraseña, y eso es lo que lo
hace útil para probar uno. No ofrece confidencialidad: el bloqueo se calcula a partir de la
semilla de la ejecución y la contraseña, para que la misma receta dé el mismo archivo en todas las
máquinas, y las contraseñas se escriben en el manifiesto junto al archivo para que una prueba
pueda abrirlo.

## 🧾 El manifiesto

Se escribe junto a los archivos al final de cada ejecución, también de una interrumpida. Una
entrada por archivo:

```json
{
  "manifest_version": "1.0",
  "tool": { "name": "testing-files-generator", "version": "1.0.0" },
  "run": {
    "id": "run_b359aa8d94",
    "seed": 0,
    "command": "tfg generate --format png --size 2mb --out ./out",
    "platform": { "os": "windows", "arch": "amd64" },
    "complete": true
  },
  "summary": {
    "file_count": 1,
    "total_bytes": 2097152,
    "by_format": { "png": 1 },
    "by_expected": { "unspecified": 1 }
  },
  "files": [
    {
      "path": "files_0001.png",
      "bytes": 2097152,
      "format": "png",
      "fidelity": "full",
      "determinism": "byte",
      "seed": "8dc2d18c",
      "hashes": { "sha256": "1a1f7c..." },
      "properties": { "width": 640, "height": 480 },
      "expected": {
        "outcome": "unspecified",
        "detail": "No expectation was declared for this file.",
        "confidence": "policy_dependent"
      }
    }
  ]
}
```

Se añade `recipe_hash` cuando la ejecución viene de una receta, y `preset` y `overrides` cuando
viene de un preset - así siempre se puede seguir un manifiesto hasta lo que lo produjo.

Cada entrada lleva además `target_id`, el id del lote de la receta que produjo el archivo, y
`summary.by_target` cuenta los archivos de cada lote. Así, una receta con varios lotes se puede
comprobar lote a lote sin leer nombres de archivo.

Un archivo cuya prueba es un nombre que ningún disco guarda, como `../climbed_out.jpg`, se escribe
con un nombre corriente, y su entrada lleva el otro en `send_as`. Sube el archivo con ese nombre.
`tfg` nunca lo usa como ruta: `verify` y `cleanup` se guían solo por `path`.

## 🖥️ La ventana de escritorio

El mismo motor con una ventana encima, para las pruebas que no se hacen con scripts. No es una
versión recortada: una prueba compara las dos interfaces función por función, y todo lo que solo
una de ellas puede hacer tiene que declararse y justificarse en lugar de alejarse sin que nadie lo
note.

Seis pantallas - un lote, presets, varios lotes a la vez, herramientas, preferencias y acerca de.
Muestra lo que ocuparía una ejecución antes de escribir nada, informa del progreso mientras
trabaja y se puede cancelar a medias sin dejar un archivo a medio escribir. Preferencias dice qué
guarda la ventana entre una ejecución y otra, y tiene los interruptores de los [asistentes de
IA](#-asistentes-de-ia-mcp).

La ventana habla 19 idiomas: alemán, checo, chino simplificado, chino tradicional, coreano,
español, francés, indonesio, inglés, italiano, japonés, neerlandés, polaco, portugués de Brasil,
rumano, ruso, turco, ucraniano y vietnamita. Se abre en el idioma de tu sistema cuando es uno de
ellos, y en inglés en los demás casos. En Preferencias puedes elegir otro. Solo cambia de idioma
la ventana - los archivos, las recetas, los manifiestos y la línea de comandos no. El japonés, el
coreano y el chino se dibujan con una fuente de tu sistema, así que un sistema que no la tenga
muestra signos de interrogación en lugar de las letras.

Una carpeta soltada sobre la ventana se convierte en la carpeta de salida, y en la pantalla
Herramientas un archivo o una carpeta que sueltes va al campo de la herramienta elegida, igual que
si lo escogieras con Elegir... Suelta uno cada vez. Lo que el campo no admite se rechaza con una
frase debajo de él, y el campo conserva lo que tenía.

Puedes generar en la misma carpeta de salida una y otra vez. Una ejecución en una carpeta que ya
contiene otra anterior se añade a su lado: cada nombre de la ejecución, también el de su
manifiesto, recibe un número, como `files-2_0001.pdf` y `manifest-2.json`, y nada de lo que ya
estaba cambia. El interruptor, Añadir junto a ejecuciones anteriores, está debajo de la carpeta de
salida y se queda activado si no lo desactivas. Desactivado, una ejecución así se rechaza, igual
que en la línea de comandos sin `--number-if-taken`.

Copiar comando, en las pantallas Un lote, Presets, Varios lotes y Herramientas, pone en el
portapapeles el comando `tfg` que hace lo mismo que haría la pantalla, así que un conjunto que has
encontrado en la ventana puede pasar a un script o a un pipeline. En Varios lotes copia dos
comandos: uno guarda la receta de la pantalla como `tfg-recipe-<12 characters>.yaml` en la carpeta
en la que está abierto el terminal, y el otro ejecuta `tfg generate` con ese archivo. El nombre
sale de la propia receta, así que pegar otra vez los mismos comandos escribe el mismo archivo.
Está escrito para PowerShell en Windows y para bash o zsh en macOS y Linux. Empieza por `tfg`
cuando un terminal lo encuentra con ese nombre, o por la ruta completa de un `tfg` junto a la
ventana cuando está ahí, y la ventana lo dice cuando no encuentra ninguno de los dos. Un valor con
comillas dobles necesita PowerShell 7.3 o posterior, no Windows PowerShell 5.1, y la ventana
también lo dice. Los ajustes que la ventana rechazaría se rechazan también aquí, debajo de sus
campos, y no se copia nada.

Abrir receta, en la pantalla Varios lotes, lee un archivo de receta en el formulario, para que
puedas revisar un conjunto, cambiarlo y ejecutarlo. Un archivo que la pantalla no puede abrir se
rechaza con los motivos, y el formulario se queda como estaba.

<p>
  <img src="web/public/assets/window/single-batch.png" width="49%" alt="La pantalla Un lote de la ventana: un formato, un tamaño, cuántos archivos, un daño y adónde van">
  <img src="web/public/assets/window/presets.png" width="49%" alt="La pantalla Presets de la ventana, con la pregunta que responde el preset elegido y lo que suele encontrar">
</p>
<p>
  <img src="web/public/assets/window/several-batches.png" width="49%" alt="La pantalla Varios lotes de la ventana, donde cada lote tiene su propio formato, tamaño y daño, con el botón Abrir receta arriba">
  <img src="web/public/assets/window/tools.png" width="49%" alt="La pantalla Herramientas de la ventana, donde la suma de comprobación de un archivo coincide con la que se comparó">
</p>

## 🤖 Asistentes de IA (MCP)

`tfg mcp` es un servidor MCP local. Conéctalo a Claude, Copilot, Codex, Gemini CLI u otra
aplicación de asistente y di qué archivos necesita tu prueba, por ejemplo "cinco facturas PDF de
300 KB y un PNG justo por encima de nuestro límite de 10 MB". El asistente te muestra el plan y
después crea los archivos con su manifiesto, o te da una receta para que la ejecutes tú.

Nada funciona hasta que lo permites. Crea una carpeta para los archivos de prueba, ábrela y añade
el texto para tu aplicación:

```
mkdir test-files
tfg mcp allow act --folder ./test-files
tfg mcp config claude-code
```

| comando | qué hace |
|---|---|
| `tfg mcp allow read [--folder <dir>]` | deja que los asistentes pregunten qué se puede crear, lo planifiquen y lean archivos en la carpeta |
| `tfg mcp allow act [--folder <dir>]` | deja que además creen archivos en la carpeta |
| `tfg mcp config <app>` | muestra el texto que añade el servidor a una aplicación y dónde va. Sin aplicación, enumera las que conoce |
| `tfg mcp status [--json]` | dice qué está permitido ahora |
| `tfg mcp deny [act] [--folder <dir>]` | lo retira: todo, solo la creación de archivos, o una carpeta |
| `tfg mcp` | el propio servidor, que inicia la aplicación |

La ventana tiene los mismos interruptores en Preferencias, Asistentes de IA.

- **Se queda en tu equipo.** La aplicación inicia `tfg` allí y habla con él directamente. No se
  abre ningún puerto ni se establece ninguna conexión.
- **Trabaja solo en las carpetas que abres.** Una ruta o un enlace que lleva fuera de ellas se
  rechaza, y también abrir tu carpeta personal o un disco entero.
- **Nunca sobrescribe un archivo**, y solo puede eliminar los que ha creado él mismo en la misma
  sesión, después de mostrar la lista.
- **Lo que lee el asistente llega a la empresa que lo ofrece.** Los nombres de archivo, los planes
  y los manifiestos pasan a formar parte de tu conversación, así que abre una carpeta con archivos
  de prueba y no una con datos de clientes.

[Los asistentes de IA en el sitio web](https://testingfilesgenerator.donislawdev.com/docs/mcp/)
(en inglés) enumera todas las herramientas del servidor y la configuración de cada aplicación.

## ⚙️ Uso en CI

Está hecho para eso. Cada final tiene su propio código de salida, la salida que leen las máquinas
va a la salida estándar, y una ejecución fallida no escribe nada allí:

| código | significado |
|---|---|
| `0` | todo ha funcionado |
| `1` | un error inesperado dentro de la herramienta |
| `2` | comando u opción incorrectos |
| `3` | la receta no es válida |
| `4` | el formato no puede hacer lo que se ha pedido |
| `5` | ha fallado una lectura o una escritura |
| `6` | no hay espacio suficiente en el disco |
| `7` | `verify` ha encontrado una diferencia, o una herramienta ha encontrado lo que busca: una suma de comprobación que no coincide, un archivo comprimido que no es seguro descomprimir, una respuesta que el manifiesto no espera |
| `8` | la ejecución ha terminado, pero no se ha producido todo |
| `130` / `143` | interrumpida con Ctrl+C, o detenida por una señal |

```yaml
- name: build the fixtures
  run: tfg generate fixtures.yaml --out ./fixtures

- name: run the tests
  run: pytest tests/

- name: nothing moved
  run: tfg verify ./fixtures/manifest.json
```

Una receta no válida **no escribe ningún archivo** e informa de todos los problemas a la vez, cada
uno con el ajuste al que se refiere. Una ejecución detenida con Ctrl+C deja igualmente un
manifiesto, y nunca un archivo a medio escribir.

### En GitHub Actions

En un runner de Linux, la imagen de Docker no necesita ningún paso de instalación:

```yaml
- name: build the fixtures
  run: docker run --rm --network none --user "$(id -u):$(id -g)" -v "$PWD:/work" ghcr.io/donislawdev/tfg:1.0.0 generate fixtures.yaml --out fixtures
```

Indica la versión en lugar de `latest`, para que la misma receta dé los mismos bytes también el
mes que viene.

Los runners de Windows y macOS no pueden ejecutar esa imagen. Allí, descarga el archivo comprimido
para el runner, compruébalo y ponlo en el PATH. Después, todos los pasos siguientes, en cualquier
shell, tienen `tfg`. La suma de comprobación dice que el archivo ha llegado entero, y la
attestation dice que lo creó el workflow de publicación de este proyecto. Esa attestation se hace
sobre los archivos tal como se publican, después de firmarlos, y por eso el comando nombra el
predicado SPDX. En macOS esto necesita un runner con Apple Silicon, como `macos-latest`, porque es
la única compilación para Mac que hay.

```yaml
- name: install tfg
  shell: bash
  env:
    GH_TOKEN: ${{ github.token }}
  run: |
    version=1.0.0
    arch=amd64
    if [ "$RUNNER_ARCH" = ARM64 ]; then arch=arm64; fi
    case "$RUNNER_OS" in
      Windows) archive="tfg_${version}_windows_${arch}.zip" ;;
      macOS) archive="tfg_${version}_macos_arm64.tar.gz" ;;
      *) archive="tfg_${version}_linux_${arch}.tar.gz" ;;
    esac
    cd "$RUNNER_TEMP"
    url="https://github.com/donislawdev/TestingFilesGenerator/releases/download/v$version"
    curl -fsSLO "$url/$archive"
    curl -fsSLO "$url/verify-SHA256SUMS.txt"
    grep " $archive\$" verify-SHA256SUMS.txt | shasum -a 256 -c
    gh attestation verify "$archive" --repo donislawdev/TestingFilesGenerator \
      --predicate-type https://spdx.dev/Document/v2.3
    mkdir tfg
    if [ "${archive##*.}" = zip ]; then unzip -q "$archive" -d tfg; else tar -xzf "$archive" -C tfg; fi
    echo "$RUNNER_TEMP/tfg" >> "$GITHUB_PATH"
```

### Un script de PowerShell necesita una línea más

PowerShell no transmite el código de salida de un programa fuera de un archivo `.ps1`. Ejecuta uno
con `-File` y el script responde `0` incluso cuando la herramienta que lleva dentro se ha negado a
hacer el trabajo, así que una compilación que debería salir en rojo sale en verde:

```powershell
tfg generate fixtures.yaml --out ./fixtures
exit $LASTEXITCODE
```

Esa última línea es todo lo que hace falta. Así funciona PowerShell y no tiene que ver con esta
herramienta, que en ambos casos devuelve el código de la tabla de arriba. `cmd`, `bash` y `zsh` no
necesitan nada más.

## ❓ Preguntas

### ¿En qué se diferencia de `dd`, `fsutil` o `truncate`?

Esos comandos te dan un archivo del tamaño correcto lleno de nada. Un archivo de 2 MB llamado
`photo.png` hecho así no es un PNG, así que cualquier cosa que lo analice de verdad lo rechaza por
el motivo equivocado - y tu prueba también pasa por el motivo equivocado. Aquí es un PNG real de
exactamente 2 MB que se abre en un visor de imágenes, y llega con una declaración de cómo debe
tratarlo tu sistema.

### ¿Es gratis? ¿Puedo usarlo en el trabajo?

Sí a las dos preguntas. Es GPL-3.0 y no cuesta nada.

### ¿Puedo usar los archivos generados en un producto de código cerrado?

Sí. La licencia cubre el código de la herramienta, no lo que la herramienta produce. Los archivos,
recetas y manifiestos generados son una salida y no obras derivadas, así que puedes subirlos al
repositorio y distribuirlos sin ninguna obligación.

### ¿Contienen los archivos datos personales reales?

No. Todo lo que hay dentro se sintetiza a partir de una semilla. No se lee ningún conjunto de
datos, no se contacta con ningún servicio y no se incrusta contenido de terceros.

### ¿Obtendré los mismos archivos en otra máquina?

Sí, byte a byte, con la misma receta y la misma semilla. El proyecto lo prueba en cada cambio, y
romperlo exige una versión mayor.

### ¿Necesita internet?

Nunca. No hay telemetría, ni comprobación de actualizaciones, ni cliente en la nube, y el binario
de la línea de comandos ni siquiera lleva compilada una pila de red.

La ventana tiene dos enlaces, Donar y GitHub, y al pulsar uno se entrega su dirección a tu
navegador. Esa conexión la hace tu navegador, si tú se lo pides. El programa nunca abre ninguna.

Si le conectas un asistente de IA, la aplicación de ese asistente suele funcionar por internet, y
lo que responde `tfg mcp` pasa a tu conversación. Eso está desactivado hasta que lo permites.

### ¿Por qué una ejecución sobre miles de archivos es más lenta en Windows?

Porque Windows cobra más por cada ruta que mira, y un comando que recorre miles de archivos mira
miles de rutas.

Medido en la misma máquina con 3000 archivos de 1 kB: `verify` tarda unos 0,9 segundos en Windows
y unos 0,2 segundos en Linux dentro de un contenedor. La profundidad de tu carpeta de salida
cambia la cifra de Windows - los mismos 3000 archivos se comprueban en más o menos la mitad de ese
tiempo desde una ruta corta como `C:\fixtures`, porque cada carpeta por encima de ellos forma
parte de lo que se mira.

Si un antivirus vigila la carpeta en la que generas, excluirla también ayuda. Los archivos que
escribe esta herramienta se inventan a partir de una semilla y no contienen nada que encontrar.

### ¿Y si pido algo imposible?

Obtienes un error que dice por qué, con una sugerencia, y ningún archivo. El silencio y el
redondeo en silencio son las dos cosas que esta herramienta no hace.

### ¿Puedo generar un archivo roto a propósito?

Sí. Añade `--damage zero-head` y el archivo sale con exactamente el tamaño pedido y con sus
primeros bytes sobrescritos con ceros. La mayoría de los lectores lo rechaza, y en la mayoría de
los formatos el manifiesto dice que tu sistema debe rechazarlo. `--damage truncate` corta el final
y `--damage append-junk` escribe bytes después de él, siempre con el tamaño pedido, y el
manifiesto dice dónde cayó un corte. Otros cinco rompen una parte de un PDF.
[`tfg damage`](#tfg-damage) enumera lo que puede hacer esta versión, qué admite cada daño y dónde
el resultado depende de tu sistema.

```
tfg generate --format png --size 2mb --damage zero-head --out ./zero-head
```

### ¿Qué formatos vienen después?

`7z` y `mp3`.

## 🚧 En qué punto está

Un alcance honesto, porque una herramienta que promete de más te hace perder la tarde.

**Funciona de principio a fin:** todos los formatos, presets, daños y herramientas de arriba, las
recetas, la ventana de escritorio, `generate`, `validate`, `verify`, `cleanup`, los conjuntos
alrededor de un límite, el contenido de los archivos comprimidos, los rangos de tamaño, los
ajustes de cada formato, los manifiestos y todos los códigos de salida de arriba.

**Todavía no está:** los formatos `7z` y `mp3`, y las claves de receta enumeradas en [Todavía no
disponible](#todavía-no-disponible). Las descargas de Linux no están firmadas.

¿Has encontrado un problema o quieres un formato? El [registro de
incidencias](https://github.com/donislawdev/TestingFilesGenerator/issues) está abierto, y también
la conversación sobre qué se construye después.

¿Quieres ayudar? [CONTRIBUTING.md](CONTRIBUTING.md) (en inglés) dice qué debe cumplir un cambio
para poder entrar, y cómo traducir la ventana a otro idioma sin escribir nada de Go.

## 🔒 Todo lo que hay dentro de un archivo generado es inventado

El contenido se sintetiza a partir de una semilla. Los nombres, direcciones, correos electrónicos,
direcciones IP, marcas de tiempo, números de factura, líneas de log y todos los demás valores los
produce un algoritmo y no describen a nadie. No se representa a ninguna persona, empresa, cuenta
ni sistema real, y cualquier parecido con uno real es una coincidencia.

Tampoco se copia nada de ningún sitio. La herramienta no lee ningún conjunto de datos, no contacta
con ningún servicio y no incrusta contenido de terceros - el vocabulario del que se sirve es una
lista corta de palabras inglesas corrientes escrita para este proyecto. Por eso también es seguro
subir el resultado a un repositorio: un fixture generado aquí no lleva datos personales, así que
no convierte tu repositorio en algo sobre lo que una normativa de privacidad tenga algo que decir.

Hay dos cosas que esto no promete. Un valor generado puede coincidir con uno real por casualidad,
como cualquier cadena aleatoria, así que trata una dirección de correo generada como inutilizable
y no como libre - no envíes nada a ella. Y los archivos están hechos para poner a prueba
programas, no para parecerle convincentes a un lector, así que no sustituyen a unos datos de
producción anonimizados cuando lo que necesitas son distribuciones realistas.

## 📄 Licencia

Copyright (C) 2026 DonislawDev. El proyecto se desarrolla con un flujo de trabajo asistido por IA.

Publicado bajo la Licencia Pública General de GNU, versión 3. El texto completo está en
[LICENSE](LICENSE). Ejecuta `tfg license` para ver la versión corta, con lo que significa para los
archivos que generas.

En el binario va compilado código de otros proyectos. Sus licencias y avisos de copyright están en
[THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).

**Los archivos que generas son tuyos.** Usar esta herramienta no pone tu proyecto bajo la GPL.

---

Si esto te ahorra una tarde, una estrella ayuda a que lo encuentren otras personas que hacen
pruebas - y puedes [apoyar el proyecto](https://donislawdev.com/support/).
