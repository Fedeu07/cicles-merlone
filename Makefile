# Cicles Merlone — comandos del proyecto.
#
# Todos los comandos corren dentro del contenedor de desarrollo (Docker), así no
# se instala nada en la computadora. Con NATIVO=1 corren directo en la máquina
# (lo usa la integración continua de GitHub, que ya tiene Go y Node).
#
#   make ayuda      → lista de comandos

SHELL := /bin/bash
.DEFAULT_GOAL := ayuda

MODULO   := github.com/Fedeu07/cicles-merlone
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X $(MODULO)/internal/version.Version=$(VERSION)
BINARIO  := cicles-merlone

COMPOSE  := HOST_UID=$(shell id -u) HOST_GID=$(shell id -g) docker compose -f docker/compose.yaml

ifeq ($(NATIVO),1)
  EN_ENTORNO := bash -c
else
  EN_ENTORNO := $(COMPOSE) run --rm dev bash -c
endif

.PHONY: ayuda entorno deps dev build build-windows test test-go test-web e2e \
        lint formatear check ejemplos limpiar limpiar-entorno

ayuda: ## Muestra esta ayuda
	@echo "Comandos disponibles:"
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

entorno: ## Construye la imagen del entorno de desarrollo (una sola vez)
	$(COMPOSE) build

deps: ## Instala las dependencias (Go y Node) dentro del entorno
	$(EN_ENTORNO) 'go mod download && cd web && npm ci'

dev: deps ## Modo desarrollo: interfaz con recarga automática en http://localhost:5173
	@(sleep 6; google-chrome http://localhost:5173 >/dev/null 2>&1 || xdg-open http://localhost:5173 >/dev/null 2>&1) &
	$(COMPOSE) run --rm --service-ports dev bash scripts/dev.sh

build: deps ## Compila el programa para Linux y lo deja en ./cicles-merlone
	$(EN_ENTORNO) 'cd web && npm run build && cd .. && CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARIO) ./cmd/cicles-merlone'
	@echo "Listo: ./$(BINARIO) (versión $(VERSION))"

build-windows: deps ## Compila el programa para Windows en dist/CiclesMerlone.exe
	$(EN_ENTORNO) 'cd web && npm run build && cd .. && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS) -H windowsgui" -o dist/CiclesMerlone.exe ./cmd/cicles-merlone'

test: test-go test-web ## Corre todas las pruebas unitarias e integración

test-go: ## Pruebas de Go (lógica, lectura de listas, base de datos, servidor)
	$(EN_ENTORNO) 'go test -race -count=1 ./...'

test-web: ## Pruebas de la interfaz (Vitest)
	$(EN_ENTORNO) 'cd web && npm test'

e2e: deps ## Pruebas de punta a punta con navegador (Playwright)
	$(EN_ENTORNO) 'cd web && npm run build && cd .. && CGO_ENABLED=0 go build -o web/e2e/.servidor/$(BINARIO) ./cmd/cicles-merlone && cd web && npm run e2e'

lint: ## Revisa formato y calidad del código
	$(EN_ENTORNO) 'test -z "$$(gofmt -l cmd internal tools)" || { echo "Archivos sin formatear:"; gofmt -l cmd internal tools; exit 1; } && go vet ./... && go tool staticcheck ./... && cd web && npm run lint'

formatear: ## Formatea todo el código
	$(EN_ENTORNO) 'gofmt -w cmd internal tools && cd web && npm run format'

check: lint test e2e ## Todo lo que tiene que pasar antes de subir un cambio

ejemplos: ## Regenera las listas de ejemplo de testdata/listas (datos inventados)
	$(EN_ENTORNO) 'go run ./tools/generar-ejemplos testdata/listas'

limpiar: ## Borra lo compilado (no toca tus datos)
	rm -rf $(BINARIO) dist web/e2e/.servidor web/test-results web/playwright-report
	find internal/web/dist -mindepth 1 ! -name .gitkeep -delete

limpiar-entorno: ## Borra la imagen de Docker y sus cachés (se recrean con make entorno)
	$(COMPOSE) down --volumes --rmi local
