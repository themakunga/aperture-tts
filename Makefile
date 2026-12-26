GO ?= go
BIN_DIR ?= $(HOME)/.local/bin
DATA_DIR ?= $(if $(XDG_DATA_HOME),$(XDG_DATA_HOME),$(HOME)/.local/share)/aperture-tts
MODELS_SOURCE ?= models
VOICE ?=
FORCE ?= 0

COMMANDS := aperture-tts aperture-chat aperture-hook aperture-models glados wheatley cave
TUI_COMMANDS := aperture-tts aperture-chat
VOICES := glados/es glados/en wheatley/es wheatley/en cave/es cave/en

.PHONY: build test run run-chat login-chat chat-models install install-tui install-voice install-voices download-voice-glados-en download-voice-glados-es \
	uninstall uninstall-tui uninstall-voice uninstall-voices

build:
	@mkdir -p bin
	@set -e; for name in $(COMMANDS); do $(GO) build -o "bin/$$name" "./cmd/$$name"; done

test:
	$(GO) test ./...

run:
	$(GO) run ./cmd/aperture-tts

run-chat:
	$(GO) run ./cmd/aperture-chat

login-chat:
	$(GO) run ./cmd/aperture-chat --login

chat-models:
	$(GO) run ./cmd/aperture-chat --models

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
	@set -e; for name in $(TUI_COMMANDS); do $(GO) build -o "bin/$$name" "./cmd/$$name"; done
	@set -e; for name in $(TUI_COMMANDS); do \
		if [ -e "$(BIN_DIR)/$$name" ] && ! cmp -s "bin/$$name" "$(BIN_DIR)/$$name" && [ "$(FORCE)" != 1 ]; then \
			echo "Refusing to overwrite $(BIN_DIR)/$$name; use FORCE=1." >&2; exit 1; \
		fi; \
	done
	@set -e; for name in $(TUI_COMMANDS); do install -m 755 "bin/$$name" "$(BIN_DIR)/$$name"; done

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
	@set -e; for name in $(TUI_COMMANDS); do rm -f "$(BIN_DIR)/$$name"; done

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

# Training configuration
UV ?= uv
TRAIN_PYTHON ?= .venv-training/bin/python
TRAIN_SCRIPT := scripts/training/train.py
TRAIN_VERSION ?= 1.0.0

TRAIN_TARGETS := train train-status train-export train-publish train-clean

TRAIN_VOICES := wheatley/en wheatley/es cave/en cave/es
# TRAIN_VOICES += glados/en glados/es

ifneq ($(filter $(TRAIN_TARGETS),$(MAKECMDGOALS)),)

TRAIN_ARGS := $(wordlist 2,3,$(MAKECMDGOALS))
TRAIN_CHARACTER := $(word 1,$(TRAIN_ARGS))
TRAIN_LANGUAGE := $(word 2,$(TRAIN_ARGS))

ifneq ($(words $(MAKECMDGOALS)),3)
$(error Usage: make <train target> <wheatley|cave|cave-johnson> <en|es>)
endif
ifneq ($(words $(filter $(TRAIN_TARGETS),$(MAKECMDGOALS))),1)
$(error Specify exactly one training target)
endif
ifeq ($(filter $(TRAIN_CHARACTER),wheatley cave cave-johnson),)
$(error Unsupported training character: $(TRAIN_CHARACTER))
endif
ifeq ($(filter $(TRAIN_LANGUAGE),en es),)
$(error Unsupported training language: $(TRAIN_LANGUAGE))
endif
ifneq ($(word 1,$(MAKECMDGOALS)),$(filter $(TRAIN_TARGETS),$(MAKECMDGOALS)))
$(error The training target must come first)
endif

.PHONY: $(TRAIN_ARGS)

$(TRAIN_ARGS):
	@:

endif

.PHONY: train-setup train-all $(TRAIN_TARGETS)

train-setup:
	$(UV) venv --python 3.12 .venv-training
	$(UV) pip install \
		--python "$(TRAIN_PYTHON)" \
		-r scripts/training/requirements.txt

train:
	$(TRAIN_PYTHON) $(TRAIN_SCRIPT) train \
		"$(TRAIN_CHARACTER)" "$(TRAIN_LANGUAGE)"

train-status:
	$(TRAIN_PYTHON) $(TRAIN_SCRIPT) status \
		"$(TRAIN_CHARACTER)" "$(TRAIN_LANGUAGE)"

train-export:
	$(TRAIN_PYTHON) $(TRAIN_SCRIPT) export \
		"$(TRAIN_CHARACTER)" "$(TRAIN_LANGUAGE)"

train-publish:
	$(TRAIN_PYTHON) $(TRAIN_SCRIPT) publish \
		"$(TRAIN_CHARACTER)" "$(TRAIN_LANGUAGE)" \
		--version "$(TRAIN_VERSION)"

train-clean:
	$(TRAIN_PYTHON) $(TRAIN_SCRIPT) clean \
		"$(TRAIN_CHARACTER)" "$(TRAIN_LANGUAGE)"

train-all:
	@set -e; for voice in $(TRAIN_VOICES); do \
		$(TRAIN_PYTHON) $(TRAIN_SCRIPT) train \
			"$${voice%/*}" "$${voice#*/}"; \
	done
