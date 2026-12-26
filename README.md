# Aperture TTS

[English](README.md) | [Español](README.es.md)

![Aperture TTS terminal banner with two portals and an audio waveform](assets/banner.svg)

[![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: Non-Commercial](https://img.shields.io/badge/license-non--commercial-F28C28)](LICENSE)
![Languages: English and Spanish](https://img.shields.io/badge/languages-English%20%7C%20Spanish-008F95)
[![Pre-commit](https://img.shields.io/badge/pre--commit-enabled-FAB040?logo=pre-commit&logoColor=black)](https://pre-commit.com/)

Licensed under the [Aperture TTS Non-Commercial License](LICENSE).

Local text-to-speech commands, a voice-testing terminal UI, and a conversational
terminal chat for GLaDOS, Wheatley, and Cave Johnson in Spanish and English. The Go application runs the original English
GLaDOS ONNX models through ONNX Runtime and supports compatible Piper voices
and the original English GLaDOS command as alternative engines. Character
models are distributed separately.

## Install

### Download a release

Download the archive for your system from [GitHub Releases](https://github.com/themakunga/aperture-tts/releases/latest)
once a release has been published. Archives contain all seven commands, the
configuration example, and license notices. Available targets are Linux and
macOS on `amd64` and `arm64`, and Windows on `amd64`. Models, Piper, and ONNX
Runtime are installed separately.

Each release also provides `aperture-tts` and `aperture-chat` as individual
downloads named `<command>_<version>_<os>_<arch>` (with `.exe` on Windows).
For example, after downloading the macOS ARM64 files, replace the version below
with the release version and install them under their command names:

```sh
mkdir -p ~/.local/bin
install -m 755 aperture-tts_v1.0.0_darwin_arm64 ~/.local/bin/aperture-tts
install -m 755 aperture-chat_v1.0.0_darwin_arm64 ~/.local/bin/aperture-chat
```

On Windows, rename the downloaded files to `aperture-tts.exe` and
`aperture-chat.exe` if you want to use those command names. The individual
binaries still require the voice models and any runtime dependencies described
below. The archives also contain the other commands and license notices.

On Linux or macOS, replace the filename with the downloaded archive:

```sh
tar -xzf aperture-tts_v1.0.0_darwin_arm64.tar.gz
cd aperture-tts_v1.0.0_darwin_arm64
mkdir -p ~/.local/bin
cp aperture-tts aperture-chat aperture-hook aperture-models glados wheatley cave ~/.local/bin/
```

Choose `linux_amd64`, `linux_arm64`, `darwin_amd64`, or `darwin_arm64` for your
system, and ensure `~/.local/bin` is on `PATH`.

On Windows x64, in PowerShell, replace the filename and version as needed:

```powershell
Expand-Archive .\aperture-tts_v1.0.0_windows_amd64.zip -DestinationPath .
cd .\aperture-tts_v1.0.0_windows_amd64
.\aperture-tts.exe
```

Keep the directory on `PATH` to invoke the commands elsewhere. Windows playback
requires a configured audio player executable that accepts a WAV path; see
`player` in `config.example.yaml`. To save audio without playback, use
`--output speech.wav --no-play`. Download voice models with
`aperture-models --dir <models-directory> glados es` or `glados en`, and set
`APERTURE_TTS_MODELS` to that directory if it is not a default search path.
English GLaDOS also requires the ONNX Runtime shared library; Piper voices
require Piper. See the voice sections below.

Each release includes a `SHA256SUMS` file for checking the archives and individual binaries. The
release workflow is run manually from GitHub Actions, with a patch, minor, or
major increment or an explicit version. It checks the code before publishing.

### Build from source

Install Go 1.26.12 or later and build the commands. Piper is required for Piper
voices; the native English GLaDOS voice requires CGO and ONNX Runtime 1.23 or
later as a shared library:

```sh
go install ./cmd/...
```

This installs `glados`, `wheatley`, `cave`, `aperture-tts`, `aperture-chat`,
`aperture-hook`, and `aperture-models` in `$(go env GOPATH)/bin`. Ensure that directory is on `PATH`.
On macOS, playback uses `afplay`; on Linux, it uses the first available of
`pw-play`, `paplay`, and `aplay`. A different executable can be configured.

Place a Piper ONNX model and its JSON configuration at:

```text
~/.local/share/aperture-tts/models/<character>/<language>/model.onnx
~/.local/share/aperture-tts/models/<character>/<language>/model.onnx.json
```

Characters are `glados`, `wheatley`, and `cave`; languages are `es` and `en`.
When running from the project directory, `models/` is also searched. Models
must be acquired or trained separately. A missing voice returns an error rather
than falling back to another character or language.

For custom paths, a different player, or the original English GLaDOS engine,
copy [config.example.yaml](config.example.yaml) to the path printed by your
operating system's user configuration directory, followed by
`aperture-tts/config.yaml`. On macOS this is
`~/Library/Application Support/aperture-tts/config.yaml`; on Linux it is
`~/.config/aperture-tts/config.yaml` unless `XDG_CONFIG_HOME` is set. Paths in
the YAML file are relative to that file. `APERTURE_TTS_CONFIG` selects another
configuration, and `APERTURE_TTS_MODELS` selects another model directory.

### English GLaDOS voice

Download and install the original inference assets from the project's
[voice-model repository](https://github.com/themakunga/aperture-tts-models):

```sh
make download-voice-glados-en
make install-voice VOICE=glados/en
export ONNXRUNTIME_SHARED_LIBRARY_PATH=/absolute/path/to/libonnxruntime.dylib
glados en 'The experiment is ready.'
```

On Linux, use the path to `libonnxruntime.so`. Alternatively set
`onnx_runtime` in the YAML configuration. The downloader verifies the files
and does not overwrite existing assets with different contents. A local
`models/glados/en` directory is also discovered when running from the project.
If both original GLaDOS and Piper models are present for English GLaDOS, the
original models take precedence. Builds with CGO disabled cannot use this
engine.

The inference models and dictionaries originate from
[nimaid/GLaDOS-TTS](https://github.com/nimaid/GLaDOS-TTS) and its referenced
[dnhkng/GLaDOS release](https://github.com/dnhkng/GlaDOS/releases/tag/0.1).
The Go phonemizer follows the original implementation. See the
[third-party notice](third_party/nimaid-glados-tts/NOTICE.md) and
[MIT license](third_party/nimaid-glados-tts/LICENSE). These are pretrained
inference assets; the original training dataset is not included. Model and
character rights must be considered separately.

The optional `glados-legacy` integration requires its own Python environment;
configure it using the example in `config.example.yaml`.

### Spanish GLaDOS voice

The completed 2,000-epoch Piper model and its training checkpoint are available
in the [model repository](https://github.com/themakunga/aperture-tts-models).
The downloader retrieves only the inference model and its Piper configuration:

```sh
make download-voice-glados-es
make install-voice VOICE=glados/es
glados es 'Hola. El experimento ha terminado.'
```

Different existing files are never overwritten by the downloader. Recorded
training settings are in [configs/training/glados-es.yaml](configs/training/glados-es.yaml).
The checkpoint is available separately in the release for resuming training;
the dataset is not included. The model's source recordings and other
third-party material may be subject to separate rights.

## Command line

```sh
glados es 'Hola. La ciencia continúa.'
wheatley en 'Hello there.'
cave es --output cave.wav --no-play 'Esto es una prueba.'
printf '%s\n' 'La operación ha terminado.' | glados es
```

Options follow the language and precede the text. Output is played unless
`--no-play` is set; use `--output` to retain a WAV file. Standard input is
accepted for automation. A missing model, unavailable engine, or playback
failure produces a nonzero exit code.

## Pauses and emphasis

Use short markers in the TUI or command line:

```text
Hello...(700)(angry)Stop right there.(sarcastic)Well done.(neutral)Moving on.
```

`...(700)` inserts a pause in milliseconds; ordinary `...` remains
punctuation. Pauses are limited to 10,000 ms each and 60,000 ms total.
`(angry)`, `(happy)`, and `(sarcastic)` select simple speed and volume presets
until the next preset; `(neutral)` restores the defaults. Spanish equivalents
are `(enojado)`, `(enojada)`, `(feliz)`, `(sarcástico)`, and `(sarcástica)`;
unaccented spellings also work. These presets approximate delivery and do not
control the model's actual emotions or pitch. Unknown parenthesized text is
spoken normally. The legacy GLaDOS engine cannot change its speaking rate.

Plain punctuation is passed to the voice engine. An explicitly supported SSML
subset can control pauses, volume emphasis, and speaking rate:

```sh
glados es '<speak>Hola.<break time="500ms"/><emphasis level="strong">Escucha.</emphasis><prosody rate="80%">Más despacio.</prosody></speak>'
```

Supported elements are `speak`, `break time="..."`, `emphasis` with `strong`,
`moderate`, or `reduced`, and `prosody rate="...%"` from 50% to 200%. Pauses
are limited to 10 seconds each and one minute total. Unsupported tags produce
an error. Emphasis adjusts volume and, for strong emphasis, speed; it is not an
emotional voice control. The legacy GLaDOS engine does not support rate changes.

## Terminal UI

![Aperture TTS terminal interface showing voice selection and the Aperture Science logo](assets/exampleimg.png)

Run `aperture-tts`. Use `Ctrl+E` to edit the message and `Esc` to return to
navigation. In navigation mode, up/down select a character and left/right set
the speed for the next playback. `Tab` changes language, `Ctrl+T` cycles
themes, and `q` exits in navigation mode (`Ctrl+C` exits at any time).
`Enter` adds a line while editing; `Shift+Enter`
plays the text. Some terminals cannot distinguish `Shift+Enter`; use `Ctrl+S`
there. Text is revealed during playback using estimated timing, not word-level
alignment. The legacy GLaDOS engine cannot adjust its speaking rate.

The default theme is `aperture`. Other themes are `tokyo-night`,
`catppuccin-mocha`, `cyberpunk`, and `solarized-dark`. Set `ui.theme` in YAML
for the initial theme.

## Conversational chat

`aperture-chat` uses the same voice models, player, themes, and voice configuration
as `aperture-tts`. Install the desired character and language voice first, following
the voice setup above. The selected character also determines the conversational
personality; messages are read aloud using the selected voice and language.

### Connect a ChatGPT plan

An eligible ChatGPT plan can be connected without an API key:

1. Run `aperture-chat --login`. Open the displayed URL, sign in, and approve
   ChatGPT plan usage for the application.
2. Run `aperture-chat --models` and choose a model from the returned list.
3. Create `~/.aperture-chat.yaml` and replace `MODEL_NAME` with that model:

   ```yaml
   provider: chatgpt
   model: MODEL_NAME
   ```

4. Run `chmod 600 ~/.aperture-chat.yaml` on Unix, then start `aperture-chat`.

The app stores the ChatGPT session separately in the operating system's user
configuration directory with owner-only permissions, and renews it as needed.
Manage access and limits at [ChatGPT usage settings](https://chatgpt.com/settings/usage).
From a source checkout, `make login-chat`, `make chat-models`, and `make run-chat`
are alternatives to the installed commands.

### Connect an API provider

To use an API key instead, configure `~/.aperture-chat.yaml` with private
permissions (`chmod 600`) and your provider's API key:

```yaml
provider: openai
api_key: 'YOUR_API_KEY'
model: gpt-5.2
```

API providers are `openai` (also `codex`), `claude`, and `gemini`. Set the key
and model for the selected provider. API usage is billed separately; CLI login
credentials and ChatGPT subscriptions are not API keys.

### Chat controls

- `Ctrl+E`: edit a message; `Esc`: return to navigation.
- `Enter`: send the message. `Shift+Enter` and `Ctrl+S` also send it.
- `Up`/`Down`: select a character in navigation mode; `Left`/`Right`: change speed.
- `Tab`: change language; `Ctrl+T`: change theme.
- `Shift+Up`/`Shift+Down`: scroll the conversation.
- `q`: exit in navigation mode; `Ctrl+C`: exit at any time.

Use `--chat-config PATH` to choose a different chat configuration and
`--config PATH` for a different voice configuration. Conversation history is
held in memory and sent to the selected provider; OpenAI response storage is
disabled. No model tools are supplied. The configured local TTS engine and
audio player still run to synthesize and play responses.

## Make targets

`make build`, `make test`, and `make run` build, test, and start the TTS UI.

`make install` installs all commands into `~/.local/bin`; `make install-tui`
installs `aperture-tts` and `aperture-chat`. `make uninstall` removes the commands,
and `make uninstall-tui` removes both TUIs. Set `BIN_DIR` to use another path.

To install or remove voice files from the standard data directory:

```sh
make install-voice VOICE=glados/es
make install-voices
make uninstall-voice VOICE=glados/es
make uninstall-voices
```

The named forms also work, for example `make install-voice-glados-es` and
`make uninstall-voice-glados-es`. Installation copies models from `models/` or
the directory specified by `MODELS_SOURCE`; `install-voices` installs all
available complete model pairs or the English GLaDOS asset bundle.
Uninstall targets remove the selected installed files. Existing different
files are protected during installation; use `FORCE=1` to replace them.

## Agent hooks

`aperture-hook` emits a generic spoken notification and does not read or repeat
hook input. Connect it to the event mechanism of the agent in use:

```sh
aperture-hook --event input --character glados --lang es
aperture-hook --event failure --character wheatley --lang en
aperture-hook --event complete --character cave --lang en --text 'The experiment is complete.'
```

Events are `start`, `complete`, `failure`, `input`, and `permission`. These
commands do not install or enable hooks in any agent. Each hook needs a locally
configured voice and audio player; permission decisions remain with the user.
Use `--text` to supply a custom phrase for a personality. Do not pass private
agent event data to speech without an explicit decision to do so.

## Development

With `pre-commit` available, install the repository hooks and run checks:

```sh
pre-commit install --install-hooks
pre-commit run --all-files
go test ./...
```
