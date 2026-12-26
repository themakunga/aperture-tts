# Aperture TTS

[English](README.md) | [Español](README.es.md)

![Banner de Aperture TTS con portales y una onda de audio](assets/banner.svg)

[![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Licencia no comercial](https://img.shields.io/badge/license-non--commercial-F28C28)](LICENSE)
![Idiomas: inglés y español](https://img.shields.io/badge/languages-English%20%7C%20Spanish-008F95)
[![Pre-commit](https://img.shields.io/badge/pre--commit-enabled-FAB040?logo=pre-commit&logoColor=black)](https://pre-commit.com/)

Publicado bajo la [licencia no comercial de Aperture TTS](LICENSE).

Comandos de texto a voz y una interfaz de terminal para GLaDOS, Wheatley y
Cave Johnson en español e inglés. La aplicación Go ejecuta los modelos ONNX
originales de GLaDOS en inglés mediante ONNX Runtime y admite voces Piper y el
comando original de GLaDOS en inglés como motores alternativos. Los modelos de
personajes se distribuyen por separado.

## Instalación

### Descargar una versión publicada

Cuando se publique una versión, descarga el archivo de tu sistema desde
[GitHub Releases](https://github.com/themakunga/aperture-tts/releases/latest).
Cada archivo contiene los seis comandos, un ejemplo de configuración y avisos
de licencia. Hay versiones para Linux y macOS en `amd64` y `arm64`, y para
Windows en `amd64`. Los modelos, Piper y ONNX Runtime se obtienen por separado.

En Linux o macOS, sustituye el nombre por el archivo descargado:

```sh
tar -xzf aperture-tts_v1.0.0_darwin_arm64.tar.gz
cd aperture-tts_v1.0.0_darwin_arm64
mkdir -p ~/.local/bin
cp aperture-tts aperture-chat aperture-hook aperture-models glados wheatley cave ~/.local/bin/
```

Elige `linux_amd64`, `linux_arm64`, `darwin_amd64` o `darwin_arm64` según tu
sistema y asegúrate de que `~/.local/bin` esté en `PATH`.

En Windows x64, desde PowerShell, ajusta el nombre y la versión:

```powershell
Expand-Archive .\aperture-tts_v1.0.0_windows_amd64.zip -DestinationPath .
cd .\aperture-tts_v1.0.0_windows_amd64
.\aperture-tts.exe
```

Agrega el directorio a `PATH` para ejecutar los comandos desde otra ubicación.
Para reproducir audio en Windows, configura un ejecutable que acepte una ruta
WAV mediante `player` en `config.example.yaml`. Para guardar audio sin
reproducirlo, usa `--output speech.wav --no-play`. Descarga los modelos con
`aperture-models --dir <directorio-de-modelos> glados es` o `glados en`, y
define `APERTURE_TTS_MODELS` con ese directorio si no es una ruta predeterminada.
GLaDOS en inglés también requiere la biblioteca compartida de ONNX Runtime;
las voces Piper requieren Piper. Consulta las secciones de voces siguientes.

Cada versión incluye `SHA256SUMS` para comprobar la integridad de los archivos.
El flujo de publicación se ejecuta manualmente desde GitHub Actions: permite
elegir un incremento patch, minor o major, o indicar una versión explícita.
Las comprobaciones deben pasar antes de publicar.

### Compilar desde el código fuente

Instala Go 1.26.12 o posterior y compila los comandos. Las voces Piper requieren
Piper; GLaDOS en inglés nativo requiere CGO y ONNX Runtime 1.23 o posterior
como biblioteca compartida:

```sh
go install ./cmd/...
```

Se instalan `glados`, `wheatley`, `cave`, `aperture-tts`, `aperture-chat`, `aperture-hook` y
`aperture-models` en `$(go env GOPATH)/bin`. Agrega ese directorio a `PATH`.
En macOS la reproducción usa `afplay`; en Linux usa el primero disponible entre
`pw-play`, `paplay` y `aplay`. También puedes configurar otro ejecutable.

Coloca cada modelo Piper ONNX y su configuración JSON en:

```text
~/.local/share/aperture-tts/models/<personaje>/<idioma>/model.onnx
~/.local/share/aperture-tts/models/<personaje>/<idioma>/model.onnx.json
```

Los personajes son `glados`, `wheatley` y `cave`; los idiomas son `es` y `en`.
Al ejecutar desde el proyecto también se busca en `models/`. Los modelos deben
obtenerse o entrenarse por separado. Si falta una voz, se devuelve un error.

Para configurar rutas, reproductor o el motor original en inglés, copia
[config.example.yaml](config.example.yaml) a `aperture-tts/config.yaml` dentro
del directorio de configuración del usuario: en macOS es
`~/Library/Application Support/aperture-tts/config.yaml`; en Linux es
`~/.config/aperture-tts/config.yaml`, salvo que se configure `XDG_CONFIG_HOME`.
Las rutas relativas del YAML se resuelven desde ese archivo.
`APERTURE_TTS_CONFIG` selecciona otro archivo y `APERTURE_TTS_MODELS` otro
directorio de modelos.

### Voz de GLaDOS en inglés

Descarga e instala los archivos de inferencia del
[repositorio de modelos](https://github.com/themakunga/aperture-tts-models):

```sh
make download-voice-glados-en
make install-voice VOICE=glados/en
export ONNXRUNTIME_SHARED_LIBRARY_PATH=/ruta/absoluta/a/libonnxruntime.dylib
glados en 'The experiment is ready.'
```

En Linux usa la ruta a `libonnxruntime.so`; en Windows, la ruta a
`onnxruntime.dll`. También puedes configurar `onnx_runtime` en YAML. El
descargador verifica los archivos y no sobrescribe archivos distintos. Desde
el proyecto se detecta `models/glados/en`. Si hay modelos originales y Piper
para GLaDOS en inglés, prevalecen los originales. Las compilaciones sin CGO
no pueden utilizar este motor.

Los modelos y diccionarios provienen de
[nimaid/GLaDOS-TTS](https://github.com/nimaid/GLaDOS-TTS) y de la
[release de dnhkng/GLaDOS](https://github.com/dnhkng/GlaDOS/releases/tag/0.1)
que este referencia. El fonetizador Go sigue la implementación original.
Consulta el [aviso de terceros](third_party/nimaid-glados-tts/NOTICE.md) y la
[licencia MIT](third_party/nimaid-glados-tts/LICENSE). Son archivos de
inferencia preentrenados; no incluyen el dataset original. Los derechos de los
modelos y personajes deben considerarse por separado.

La integración opcional `glados-legacy` requiere su propio entorno Python;
configúrala con el ejemplo de `config.example.yaml`.

### Voz de GLaDOS en español

El modelo Piper entrenado durante 2.000 épocas y su checkpoint están en el
[repositorio de modelos](https://github.com/themakunga/aperture-tts-models).
El descargador obtiene únicamente el modelo de inferencia y su configuración:

```sh
make download-voice-glados-es
make install-voice VOICE=glados/es
glados es 'Hola. El experimento ha terminado.'
```

El descargador no sobrescribe archivos distintos. Los ajustes registrados del
entrenamiento están en [configs/training/glados-es.yaml](configs/training/glados-es.yaml).
El checkpoint está en la release para continuar el entrenamiento; el dataset
no está incluido. Las grabaciones y otros materiales de terceros pueden estar
sujetos a derechos independientes.

## Línea de comandos

```sh
glados es 'Hola. La ciencia continúa.'
wheatley en 'Hello there.'
cave es --output cave.wav --no-play 'Esto es una prueba.'
printf '%s\n' 'La operación ha terminado.' | glados es
```

Las opciones van después del idioma y antes del texto. El audio se reproduce
salvo que uses `--no-play`; `--output` conserva el WAV. También se acepta
entrada estándar. Una voz ausente o un error de síntesis o reproducción
genera un código de salida distinto de cero.

## Pausas y énfasis

Usa marcadores breves en la TUI o la línea de comandos:

```text
Hola...(700)(enojada)Detente.(sarcástica)Qué bien.(neutral)Continuemos.
```

`...(700)` inserta una pausa en milisegundos; `...` normal sigue siendo
puntuación. El límite es 10.000 ms por pausa y 60.000 ms en total. Los estilos
`(enojado)`, `(enojada)`, `(feliz)`, `(sarcástico)` y `(sarcástica)` modifican
velocidad y volumen hasta el siguiente estilo; `(neutral)` restaura los
valores. También se aceptan las variantes sin tilde y `(angry)`, `(happy)` y
`(sarcastic)`. Son aproximaciones, no controlan emociones ni tono real del
modelo. El texto entre paréntesis desconocido se pronuncia normalmente. El
motor GLaDOS antiguo no permite modificar la velocidad.

También se admite este subconjunto de SSML:

```sh
glados es '<speak>Hola.<break time="500ms"/><emphasis level="strong">Escucha.</emphasis><prosody rate="80%">Más despacio.</prosody></speak>'
```

Se admiten `speak`, `break time="..."`, `emphasis` con `strong`, `moderate`
o `reduced`, y `prosody rate="...%"` entre 50 % y 200 %. Las etiquetas no
admitidas producen un error. El énfasis cambia el volumen y, en `strong`,
también la velocidad; no controla emociones.

## Interfaz de terminal

![Interfaz de Aperture TTS con selección de voz y logo de Aperture Science](assets/exampleimg.png)

Ejecuta `aperture-tts`. Usa `Ctrl+E` para editar y `Esc` para volver a
navegación. En navegación, arriba y abajo seleccionan el personaje; izquierda
y derecha ajustan la velocidad. `Tab` cambia el idioma, `Ctrl+T` cambia el
tema y `q` sale en navegación (`Ctrl+C` sale en cualquier momento). Al editar,
`Enter` agrega una línea y `Shift+Enter` reproduce el texto. Si tu terminal no
distingue `Shift+Enter`, usa `Ctrl+S`. El texto aparece con tiempos estimados,
sin alineación por palabra. El motor antiguo no permite ajustar la velocidad.

El tema predeterminado es `aperture`; también están disponibles `tokyo-night`,
`catppuccin-mocha`, `cyberpunk` y `solarized-dark`. Configura `ui.theme` en
YAML para elegir el tema inicial.

## Tareas Make

`make build`, `make test` y `make run` compilan, ejecutan las pruebas e inician
la TUI. `make install` instala todos los comandos en `~/.local/bin`;
`make install-tui` instala solo `aperture-tts` y `aperture-chat`. `make uninstall`
elimina los comandos y `make uninstall-tui` elimina esas dos TUI. Usa `BIN_DIR` para cambiar la ruta.

```sh
make install-voice VOICE=glados/es
make install-voices
make uninstall-voice VOICE=glados/es
make uninstall-voices
```

También existen nombres como `make install-voice-glados-es` y
`make uninstall-voice-glados-es`. La instalación copia los archivos desde
`models/` o `MODELS_SOURCE`; `install-voices` instala todos los pares
disponibles y el conjunto de GLaDOS en inglés. La desinstalación elimina los
archivos seleccionados. Los archivos diferentes existentes están protegidos;
usa `FORCE=1` para reemplazarlos.

## Hooks para agentes

`aperture-hook` emite una notificación genérica y no lee ni repite la entrada
del hook. Conéctalo al mecanismo de eventos del agente correspondiente:

```sh
aperture-hook --event input --character glados --lang es
aperture-hook --event failure --character wheatley --lang en
aperture-hook --event complete --character cave --lang en --text 'The experiment is complete.'
```

Los eventos son `start`, `complete`, `failure`, `input` y `permission`. Estos
comandos no instalan ni activan hooks. Cada uno requiere una voz local y un
reproductor configurado; las decisiones de permisos siguen siendo del usuario.
Usa `--text` para una frase personalizada. No envíes datos privados de eventos
al sintetizador sin decidirlo explícitamente.

## Desarrollo

Con `pre-commit` disponible, instala los hooks y ejecuta las comprobaciones:

```sh
pre-commit install --install-hooks
pre-commit run --all-files
go test ./...
```
