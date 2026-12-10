#!/usr/bin/env bash
# Publica una versión nueva del programa (lo llama `make publicar VERSION=X.Y.Z`).
#
# 1. Revisa que todo esté en orden: rama main, sin cambios pendientes, igual que
#    en GitHub, la versión es nueva y hay novedades en «Sin publicar».
# 2. Corre `make check`.
# 3. Pasa lo de «Sin publicar» a la versión nueva en CHANGELOG.md.
# 4. Hace el commit, crea la etiqueta vX.Y.Z y sube las dos cosas a GitHub.
#
# Con la etiqueta, GitHub Actions (.github/workflows/publicar.yml) vuelve a
# correr todas las pruebas, compila el programa y arma la publicación. Desde ese
# momento la notebook la ve con «Buscar actualizaciones».
#
# MENSAJE_EXTRA (opcional) se agrega al final del mensaje del commit.
set -euo pipefail

cd "$(dirname "$0")/.."

error() { echo "Error: $*" >&2; exit 1; }

version="${1:-}"
version="${version#v}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || error "indicá la versión, por ejemplo: make publicar VERSION=1.2.3"
etiqueta="v$version"

[[ "$(git branch --show-current)" == "main" ]] || error "hay que publicar desde la rama main"
git diff --quiet && git diff --cached --quiet || error "hay cambios sin guardar (commit) en el repositorio"
[[ -z "$(git ls-files --others --exclude-standard)" ]] || error "hay archivos nuevos sin agregar al repositorio"
git fetch --quiet origin main --tags
[[ "$(git rev-parse HEAD)" == "$(git rev-parse origin/main)" ]] || error "main no está igual que en GitHub (hacé git pull / git push)"
git rev-parse -q --verify "refs/tags/$etiqueta" >/dev/null && error "la versión $etiqueta ya existe"

ultima="$(git tag --list 'v[0-9]*.[0-9]*.[0-9]*' --sort=-v:refname | head -n1)"
if [[ -n "$ultima" ]]; then
  mayor="$(printf '%s\n%s\n' "${ultima#v}" "$version" | sort -V | tail -n1)"
  [[ "$mayor" == "$version" && "${ultima#v}" != "$version" ]] || error "la versión tiene que ser mayor que la última ($ultima)"
fi

novedades="$(awk '/^## \[Sin publicar\]/ { d = 1; next } d && /^## \[/ { exit } d' CHANGELOG.md | grep -v '^[[:space:]]*$' || true)"
[[ -n "$novedades" ]] || error "no hay novedades en «Sin publicar» de CHANGELOG.md"

echo "==> Versión $etiqueta (última: ${ultima:-ninguna}). Novedades:"
printf '%s\n' "$novedades"
echo
echo "==> Corriendo todas las pruebas (make check)…"
make check

echo "==> Actualizando CHANGELOG.md"
fecha="$(date +%F)"
awk -v v="$version" -v f="$fecha" '
  /^## \[Sin publicar\]/ && !hecho { print; print ""; print "## [" v "] - " f; hecho = 1; next }
  { print }
' CHANGELOG.md > CHANGELOG.md.tmp
mv CHANGELOG.md.tmp CHANGELOG.md
scripts/notas-version.sh "$version" >/dev/null

mensaje="chore: publicar $etiqueta"
git add CHANGELOG.md
if [[ -n "${MENSAJE_EXTRA:-}" ]]; then
  git commit --quiet -m "$mensaje" -m "$MENSAJE_EXTRA"
else
  git commit --quiet -m "$mensaje"
fi
git tag -a "$etiqueta" -m "Cicles Merlone $etiqueta"

echo "==> Subiendo a GitHub"
git push --quiet origin main "$etiqueta"

repo="$(git remote get-url origin | sed -E 's#(git@github.com:|https://github.com/)##; s#\.git$##')"
echo
echo "Listo. GitHub está armando la publicación (tarda unos 10 minutos):"
echo "  https://github.com/$repo/actions"
echo "Cuando termine, va a estar en https://github.com/$repo/releases/tag/$etiqueta"
