# Makefile para projeto Go + GTK
# - Permite rodar o `main` ou o `previewaux` (via TARGET)
# - Possui opção para compilar blueprints (.blp -> .ui) em package/ui via `blueprint-compile`

GOCMD ?= go
GOBUILD ?= $(GOCMD) build
GORUN ?= $(GOCMD) run

# pacotes padrão (ajuste se sua estrutura for diferente)
MAIN_PKG ?= ./src/cmd/main
PREVIEW_PKG ?= ./src/cmd/previewaux

# binário/saída
BIN_DIR ?= bin
BINARY ?= app

# pasta com blueprints (.blp)
BLUEPRINT_DIR ?= src/package/ui
BLUEPRINT_COMPILE ?= blueprint-compiler compile

# TARGET default para run/build: "main" ou "previewaux"
TARGET ?= main
# UI=1 fará a compilação das blueprints antes do build
UI ?= 0

# encontra .blp (silencia erros se a pasta não existir)
BLPS := $(shell find $(BLUEPRINT_DIR) -type f -name '*.blp' 2>/dev/null)

.PHONY: help run run-main run-preview build build-main build-preview blueprints ui clean clean-ui prepare-bin fmt

help:
	@echo "Uso:"
	@echo "  make run                    # rodar o app principal (cmd/main)"
	@echo "  make run TARGET=previewaux  # rodar previewaux"
	@echo "  make run-main               # rodar o main"
	@echo "  make run-preview            # rodar o previewaux"
	@echo "  make build                  # build do app principal"
	@echo "  make build TARGET=previewaux   # build previewaux"
	@echo "  make build UI=1             # compila blueprints antes do build"
	@echo "  make blueprints             # compila .blp -> .ui (pasta: $(BLUEPRINT_DIR))"
	@echo "  make clean                  # limpa $(BIN_DIR)"

# run direcionado por TARGET
run:
	$(MAKE) run-$(TARGET)

run-main:
	$(GORUN) $(MAIN_PKG)

run-preview:
	$(GORUN) $(PREVIEW_PKG)

# build escolhe o alvo pelo TARGET
build:
	$(MAKE) build-$(TARGET)

build-main: prepare-bin
	@if [ "$(UI)" = "1" ]; then $(MAKE) blueprints; fi
	$(GOBUILD) -o $(BIN_DIR)/$(BINARY) $(MAIN_PKG)

build-preview: prepare-bin
	@if [ "$(UI)" = "1" ]; then $(MAKE) blueprints; fi
	$(GOBUILD) -o $(BIN_DIR)/previewaux $(PREVIEW_PKG)

prepare-bin:
	@mkdir -p $(BIN_DIR)

# Compila todos os .blp encontrados em package/ui para .ui
blueprints:
	@if [ -z "$(BLPS)" ]; then \
		echo "Nenhum arquivo .blp encontrado em $(BLUEPRINT_DIR)"; \
	else \
		for blp in $(BLPS); do \
			ui="$${blp%.blp}.ui"; \
			echo "Compilando $$blp -> $$ui"; \
			$(BLUEPRINT_COMPILE) "$$blp" > "$$ui" || exit 1; \
		done; \
	fi

ui: blueprints

clean:
	@echo "Removendo binários em $(BIN_DIR)..."; \
	rm -rf $(BIN_DIR)

clean-ui:
	@echo "Removendo arquivos .ui gerados (dentro de $(BLUEPRINT_DIR))..."; \
	find $(BLUEPRINT_DIR) -type f -name '*.ui' -exec rm -v {} \; || true

fmt:
	$(GOCMD) fmt ./...
