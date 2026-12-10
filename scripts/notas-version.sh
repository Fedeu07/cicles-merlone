#!/usr/bin/env bash
# Imprime las novedades de una versión tal como están en CHANGELOG.md (la
# sección «## [X.Y.Z] - fecha», sin el título). Son las notas de la
# publicación en GitHub y lo que se muestra en el programa al buscar
# actualizaciones. Falla si la sección no existe o está vacía.
#
#   scripts/notas-version.sh 1.2.3
set -euo pipefail

version="${1:?uso: notas-version.sh X.Y.Z}"
version="${version#v}"
archivo="${2:-$(dirname "$0")/../CHANGELOG.md}"

notas="$(awk -v v="$version" '
  index($0, "## [" v "]") == 1 { dentro = 1; next }
  dentro && /^## \[/ { exit }
  dentro && /^\[[^]]+\]: / { next }
  dentro { print }
' "$archivo" | sed -e '/./,$!d')"

if [[ -z "${notas//[[:space:]]/}" ]]; then
  echo "No hay novedades para la versión $version en $archivo" >&2
  exit 1
fi
printf '%s\n' "$notas"
