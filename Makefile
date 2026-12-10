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
# Versión numérica para los datos del .exe de Windows (0.0.0 si no es una versión publicada).
VERSION_NUM := $(or $(shell echo '$(VERSION)' | sed -nE 's/^v?([0-9]+\.[0-9]+\.[0-9]+)$$/\1/p'),0.0.0)

COMPOSE  := HOST_UID=$(shell id -u) HOST_GID=$(shell id -g) docker compose -f docker/compose.yaml

ifeq ($(NATIVO),1)
  EN_ENTORNO := bash -c
else
  EN_ENTORNO := $(COMPOSE) run --rm dev bash -c
endif

.PHONY: ayuda entorno deps dev build build-windows test test-go test-web e2e \
        lint formatear check ejemplos iconos publicar limpiar limpiar-entorno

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

build-windows: deps ## Compila el programa para Windows en dist/CiclesMerlone.exe (con ícono y sin consola)
	$(EN_ENTORNO) 'cd web && npm run build && cd .. && \
		go tool go-winres simply --arch amd64 --manifest gui --icon internal/bandeja/icono.ico \
			--product-name "Cicles Merlone" --file-description "Cicles Merlone - consulta de precios" \
			--product-version $(VERSION_NUM) --file-version $(VERSION_NUM) \
			--original-filename CiclesMerlone.exe --copyright "Cicles Merlone" \
			--out cmd/cicles-merlone/recursos && \
		CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS) -H windowsgui" -o dist/CiclesMerlone.exe ./cmd/cicles-merlone'
	@echo "Listo: dist/CiclesMerlone.exe (versión $(VERSION))"

test: test-go test-web ## Corre todas las pruebas unitarias e integración

test-go: ## Pruebas de Go (lógica, lectura de listas, base de datos, servidor)
	$(EN_ENTORNO) 'go test -race -count=1 ./...'

test-web: ## Pruebas de la interfaz (Vitest)
	$(EN_ENTORNO) 'cd web && npm test'

e2e: deps ## Pruebas de punta a punta con navegador (Playwright)
	$(EN_ENTORNO) 'cd web && npm run build && cd .. && CGO_ENABLED=0 go build -ldflags "-X $(MODULO)/internal/version.Version=v0.0.1" -o web/e2e/.servidor/$(BINARIO) ./cmd/cicles-merlone && cd web && npm run e2e'

lint: ## Revisa formato y calidad del código (también el código propio de Windows)
	$(EN_ENTORNO) 'test -z "$$(gofmt -l cmd internal tools)" || { echo "Archivos sin formatear:"; gofmt -l cmd internal tools; exit 1; } && \
		if LC_ALL=C grep -nP "[^\x00-\x7F]" scripts/*.ps1; then echo "Los scripts de PowerShell tienen que ser ASCII"; exit 1; fi && \
		go vet ./... && GOOS=windows go vet ./... && \
		go tool staticcheck ./... && GOOS=windows $$(go tool -n staticcheck) ./... && \
		cd web && npm run lint'

formatear: ## Formatea todo el código
	$(EN_ENTORNO) 'gofmt -w cmd internal tools && cd web && npm run format'

check: lint test e2e ## Todo lo que tiene que pasar antes de subir un cambio

ejemplos: ## Regenera las listas de ejemplo de testdata/listas (datos inventados)
	$(EN_ENTORNO) 'go run ./tools/generar-ejemplos testdata/listas'

iconos: ## Regenera el ícono de Windows (internal/bandeja/icono.ico) a partir del logo
	$(EN_ENTORNO) 'go run ./tools/generar-icono assets/marca/logo.png internal/bandeja/icono.ico'

publicar: ## Publica una versión nueva: make publicar VERSION=1.2.3 (ver docs/instalacion-y-actualizaciones.md)
	@scripts/publicar.sh '$(VERSION)'

limpiar: ## Borra lo compilado (no toca tus datos)
	rm -rf $(BINARIO) dist web/e2e/.servidor web/test-results web/playwright-report cmd/cicles-merlone/*.syso
	find internal/web/dist -mindepth 1 ! -name .gitkeep -delete

limpiar-entorno: ## Borra la imagen de Docker y sus cachés (se recrean con make entorno)
	$(COMPOSE) down --volumes --rmi local
