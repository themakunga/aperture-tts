# Aperture TTS

![Aperture TTS terminal banner with two portals and an audio waveform](assets/banner.svg)

[![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: Non-Commercial](https://img.shields.io/badge/license-non--commercial-F28C28)](LICENSE)
![Languages: English and Spanish](https://img.shields.io/badge/languages-English%20%7C%20Spanish-008F95)
[![Pre-commit](https://img.shields.io/badge/pre--commit-enabled-FAB040?logo=pre-commit&logoColor=black)](https://pre-commit.com/)

Licensed under the [Aperture TTS Non-Commercial License](LICENSE).

Local text-to-speech commands and a terminal UI for GLaDOS, Wheatley, and Cave
Johnson in Spanish and English. The Go application delegates synthesis to a
compatible Piper installation or the original English GLaDOS command. It does
not include character models.

## Install

Install Go 1.26 or later and Piper, then build the commands:

```sh
go install ./cmd/...
```

This installs `glados`, `wheatley`, `cave`, `aperture-tts`, and
`aperture-hook` in `$(go env GOPATH)/bin`. Ensure that directory is on `PATH`.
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

The original English GLaDOS engine requires its own working Python environment
and model assets. Configure its Python executable and `speak.py` path using
the `glados-legacy` example. This integration has not been validated against a
complete English model installation.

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

Run `aperture-tts`. Use `Ctrl+E` to edit the message and `Esc` to return to
navigation. In navigation mode, up/down select a character and left/right set
the speed for the next playback. `Tab` changes language, `Ctrl+T` cycles
themes, and `Ctrl+C` exits. `Enter` adds a line while editing; `Shift+Enter`
plays the text. Some terminals cannot distinguish `Shift+Enter`; use `Ctrl+S`
there. Text is revealed during playback using estimated timing, not word-level
alignment. The legacy GLaDOS engine cannot adjust its speaking rate.

The default theme is `aperture`. Other themes are `tokyo-night`,
`catppuccin-mocha`, `cyberpunk`, and `solarized-dark`. Set `ui.theme` in YAML
for the initial theme.

## Make targets

`make build`, `make test`, and `make run` build, test, and start the TUI.
`make install` installs all commands into `~/.local/bin`; `make install-tui`
installs only the TUI. `make uninstall` removes the commands, and
`make uninstall-tui` removes only the TUI. Set `BIN_DIR` to use another path.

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
available complete model pairs. Model files must be obtained separately.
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
