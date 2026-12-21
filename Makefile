GO ?= go
BIN_DIR ?= $(HOME)/.local/bin
DATA_DIR ?= $(if $(XDG_DATA_HOME),$(XDG_DATA_HOME),$(HOME)/.local/share)/aperture-tts
MODELS_SOURCE ?= models
VOICE ?=
FORCE ?= 0

COMMANDS := aperture-tts aperture-hook glados wheatley cave
VOICES := glados/es glados/en wheatley/es wheatley/en cave/es cave/en

.PHONY: build test run install install-tui install-voice install-voices \
	uninstall uninstall-tui uninstall-voice uninstall-voices

build:
	@mkdir -p bin
	@set -e; for name in $(COMMANDS); do $(GO) build -o "bin/$$name" "./cmd/$$name"; done

test:
	$(GO) test ./...

run:
	$(GO) run ./cmd/aperture-tts

install: build
	@mkdir -p "$(BIN_DIR)"
	@set -e; for name in $(COMMANDS); do \
		if [ -e "$(BIN_DIR)/$$name" ] && ! cmp -s "bin/$$name" "$(BIN_DIR)/$$name" && [ "$(FORCE)" != 1 ]; then \
			echo "Refusing to overwrite $(BIN_DIR)/$$name; use FORCE=1." >&2; exit 1; \
		fi; \
	done
	@set -e; for name in $(COMMANDS); do install -m 755 "bin/$$name" "$(BIN_DIR)/$$name"; done

install-tui:
	@mkdir -p bin "$(BIN_DIR)"
	$(GO) build -o bin/aperture-tts ./cmd/aperture-tts
	@if [ -e "$(BIN_DIR)/aperture-tts" ] && ! cmp -s bin/aperture-tts "$(BIN_DIR)/aperture-tts" && [ "$(FORCE)" != 1 ]; then \
		echo "Refusing to overwrite $(BIN_DIR)/aperture-tts; use FORCE=1." >&2; exit 1; fi
	install -m 755 bin/aperture-tts "$(BIN_DIR)/aperture-tts"

install-voice:
	@case "$(VOICE)" in glados/es|glados/en|wheatley/es|wheatley/en|cave/es|cave/en) ;; \
		*) echo "Set VOICE to a character/language, for example glados/es." >&2; exit 2;; esac
	@test -f "$(MODELS_SOURCE)/$(VOICE)/model.onnx" && test -f "$(MODELS_SOURCE)/$(VOICE)/model.onnx.json" || \
		{ echo "Missing model.onnx or model.onnx.json for $(VOICE)." >&2; exit 1; }
	@set -e; for file in model.onnx model.onnx.json; do \
		if [ -e "$(DATA_DIR)/models/$(VOICE)/$$file" ] && ! cmp -s "$(MODELS_SOURCE)/$(VOICE)/$$file" "$(DATA_DIR)/models/$(VOICE)/$$file" && [ "$(FORCE)" != 1 ]; then \
			echo "Refusing to overwrite $(DATA_DIR)/models/$(VOICE)/$$file; use FORCE=1." >&2; exit 1; \
		fi; \
	done
	@mkdir -p "$(DATA_DIR)/models/$(VOICE)"
	@install -m 644 "$(MODELS_SOURCE)/$(VOICE)/model.onnx" "$(DATA_DIR)/models/$(VOICE)/model.onnx"
	@install -m 644 "$(MODELS_SOURCE)/$(VOICE)/model.onnx.json" "$(DATA_DIR)/models/$(VOICE)/model.onnx.json"

install-voices:
	@set -e; found=0; for voice in $(VOICES); do \
		if [ -f "$(MODELS_SOURCE)/$$voice/model.onnx" ] || [ -f "$(MODELS_SOURCE)/$$voice/model.onnx.json" ]; then \
			$(MAKE) install-voice VOICE="$$voice"; found=1; \
		fi; \
	done; [ "$$found" -eq 1 ] || { echo "No voice models found in $(MODELS_SOURCE)." >&2; exit 1; }

install-voice-%:
	@$(MAKE) install-voice VOICE="$(subst -,/,$*)"

uninstall-tui:
	rm -f "$(BIN_DIR)/aperture-tts"

uninstall:
	@set -e; for name in $(COMMANDS); do rm -f "$(BIN_DIR)/$$name"; done

uninstall-voice:
	@case "$(VOICE)" in glados/es|glados/en|wheatley/es|wheatley/en|cave/es|cave/en) ;; \
		*) echo "Set VOICE to a character/language, for example glados/es." >&2; exit 2;; esac
	rm -f "$(DATA_DIR)/models/$(VOICE)/model.onnx" "$(DATA_DIR)/models/$(VOICE)/model.onnx.json"

uninstall-voices:
	@set -e; for voice in $(VOICES); do $(MAKE) uninstall-voice VOICE="$$voice"; done

uninstall-voice-%:
	@$(MAKE) uninstall-voice VOICE="$(subst -,/,$*)"
