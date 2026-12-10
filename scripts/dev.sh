#!/usr/bin/env bash
# Modo desarrollo (corre dentro del contenedor, lo invoca `make dev`):
#   - el programa en Go atiende la API en 127.0.0.1:8423 con datos de prueba
#     en local/datos-dev (no se suben al repositorio);
#   - Vite sirve la interfaz en http://localhost:5173 con recarga automática.
set -euo pipefail

go run ./cmd/cicles-merlone --sin-navegador --datos local/datos-dev &
GO_PID=$!
trap 'kill $GO_PID 2>/dev/null || true' EXIT

cd web
npm run dev
