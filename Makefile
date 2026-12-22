GO ?= go
BIN_DIR ?= $(HOME)/.local/bin
DATA_DIR ?= $(if $(XDG_DATA_HOME),$(XDG_DATA_HOME),$(HOME)/.local/share)/aperture-tts
MODELS_SOURCE ?= models
VOICE ?=
FORCE ?= 0

COMMANDS := aperture-tts aperture-hook aperture-models glados wheatley cave
VOICES := glados/es glados/en wheatley/es wheatley/en cave/es cave/en

.PHONY: build test run install install-tui install-voice install-voices download-voice-glados-en download-voice-glados-es \
	uninstall uninstall-tui uninstall-voice uninstall-voices

build:
	@mkdir -p bin
	@set -e; for name in $(COMMANDS); do $(GO) build -o "bin/$$name" "./cmd/$$name"; done

test:
	$(GO) test ./...

run:
	$(GO) run ./cmd/aperture-tts

download-voice-glados-en:
	$(GO) run ./cmd/aperture-models --dir "$(MODELS_SOURCE)" glados en

download-voice-glados-es:
	$(GO) run ./cmd/aperture-models --dir "$(MODELS_SOURCE)" glados es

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
	@set -e; files="model.onnx model.onnx.json"; \
	if [ "$(VOICE)" = glados/en ] && [ -f "$(MODELS_SOURCE)/$(VOICE)/glados.onnx" ]; then \
		files="glados.onnx glados.onnx.json phomenizer_en.onnx lang_phoneme_dict.pkl token_to_idx.pkl idx_to_token.pkl phoneme_to_id.pkl"; \
	fi; \
	for file in $$files; do \
		[ -f "$(MODELS_SOURCE)/$(VOICE)/$$file" ] || { echo "Missing $$file for $(VOICE)." >&2; exit 1; }; \
	done; \
	for file in $$files; do \
		if [ -e "$(DATA_DIR)/models/$(VOICE)/$$file" ] && ! cmp -s "$(MODELS_SOURCE)/$(VOICE)/$$file" "$(DATA_DIR)/models/$(VOICE)/$$file" && [ "$(FORCE)" != 1 ]; then \
			echo "Refusing to overwrite $(DATA_DIR)/models/$(VOICE)/$$file; use FORCE=1." >&2; exit 1; \
		fi; \
	done; \
	mkdir -p "$(DATA_DIR)/models/$(VOICE)"; \
	for file in $$files; do \
		if ! cmp -s "$(MODELS_SOURCE)/$(VOICE)/$$file" "$(DATA_DIR)/models/$(VOICE)/$$file"; then \
			install -m 644 "$(MODELS_SOURCE)/$(VOICE)/$$file" "$(DATA_DIR)/models/$(VOICE)/$$file"; \
		fi; \
	done

install-voices:
	@set -e; found=0; for voice in $(VOICES); do \
		if [ -f "$(MODELS_SOURCE)/$$voice/model.onnx" ] || [ -f "$(MODELS_SOURCE)/$$voice/model.onnx.json" ] || [ -f "$(MODELS_SOURCE)/$$voice/glados.onnx" ]; then \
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
	@if [ "$(VOICE)" = glados/en ]; then \
		for file in glados.onnx glados.onnx.json phomenizer_en.onnx lang_phoneme_dict.pkl token_to_idx.pkl idx_to_token.pkl phoneme_to_id.pkl; do \
			rm -f "$(DATA_DIR)/models/$(VOICE)/$$file"; \
		done; \
	fi

uninstall-voices:
	@set -e; for voice in $(VOICES); do $(MAKE) uninstall-voice VOICE="$$voice"; done

uninstall-voice-%:
	@$(MAKE) uninstall-voice VOICE="$(subst -,/,$*)"
