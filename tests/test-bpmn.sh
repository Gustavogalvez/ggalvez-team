#!/usr/bin/env bash
# Verifica que el generador Go reproduce el BPMN y el SVG versionados.
set -euo pipefail

repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
command -v go >/dev/null 2>&1 || {
  echo "FAIL: se requiere Go para regenerar el BPMN" >&2
  exit 1
}
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

cp -R "$repo/docs/bpmn" "$tmp/bpmn"
(cd "$tmp/bpmn" && go run gen/main.go . >/dev/null)
cmp -s "$tmp/bpmn/equipo-desarrollo-it.bpmn" "$repo/docs/bpmn/equipo-desarrollo-it.bpmn" \
  || { echo "FAIL: BPMN desincronizado respecto a docs/bpmn/gen/main.go" >&2; exit 1; }
cmp -s "$tmp/bpmn/equipo-desarrollo-it.svg" "$repo/docs/bpmn/equipo-desarrollo-it.svg" \
  || { echo "FAIL: SVG desincronizado respecto a docs/bpmn/gen/main.go" >&2; exit 1; }

(cd "$repo" && go run ./tools/validate >/dev/null)

echo "OK: BPMN y SVG sincronizados y validados"
echo "OK: pruebas del BPMN superadas"
