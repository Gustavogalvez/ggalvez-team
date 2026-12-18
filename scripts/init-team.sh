#!/usr/bin/env bash
# Instala el equipo base en un proyecto destino.
# Uso: scripts/init-team.sh <directorio-proyecto> [--force]
# Sin --force no sobrescribe archivos del equipo ya existentes.
# Hace copia de seguridad en <destino>/.team-install-backup/<marca-de-tiempo>/
# de los archivos sobrescritos con --force y de AGENTS.md antes de añadirle la
# sección del equipo.
set -euo pipefail

usage() {
  echo "Uso: $0 <directorio-proyecto> [--force]" >&2
  exit 1
}

if [[ $# -lt 1 || $# -gt 2 ]]; then
  usage
fi

target="$1"
force=0
if [[ $# -eq 2 ]]; then
  case "$2" in
    --force) force=1 ;;
    *)
      echo "Error: opción desconocida: $2" >&2
      usage
      ;;
  esac
fi

if [[ ! -d "$target" ]]; then
  echo "Error: el destino no existe o no es un directorio: $target" >&2
  exit 1
fi

src="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
target="$(cd "$target" && pwd -P)"
[[ "$target" != "$src" ]] || {
  echo "Error: el destino no puede ser el repositorio base: $target" >&2
  exit 1
}

backup_dir=""

fail() {
  echo "Error: $*" >&2
  exit 1
}

# Rechaza symlinks (incluidos rotos) y tipos incompatibles en cualquier
# componente de la ruta relativa dentro del destino.
validate_dest_rel() {
  local rel="$1"
  local current="$target"
  local -a parts
  IFS='/' read -r -a parts <<<"$rel"
  local i part last
  last=$((${#parts[@]} - 1))
  for i in "${!parts[@]}"; do
    part="${parts[$i]}"
    [[ -n "$part" ]] || continue
    current="$current/$part"
    if [[ -L "$current" ]]; then
      fail "el destino contiene un symlink no permitido: ${current#"$target"/}"
    fi
    if [[ -e "$current" ]]; then
      if [[ $i -lt $last && ! -d "$current" ]]; then
        fail "se esperaba un directorio en: ${current#"$target"/}"
      fi
      if [[ $i -eq $last && ! -f "$current" ]]; then
        fail "se esperaba un archivo regular en: ${current#"$target"/}"
      fi
    elif [[ $i -lt $last ]]; then
      return 0
    fi
  done
}

validate_backup_root() {
  local root="$target/.team-install-backup"
  if [[ -L "$root" ]]; then
    fail "el destino contiene un symlink no permitido: .team-install-backup"
  fi
  if [[ -e "$root" && ! -d "$root" ]]; then
    fail "se esperaba un directorio en: .team-install-backup"
  fi
}

backup_file() {
  local rel="$1"
  local dst="$target/$rel"
  validate_backup_root
  if [[ -z "$backup_dir" ]]; then
    local stamp candidate n
    stamp="$(date +%Y%m%d-%H%M%S)"
    candidate="$target/.team-install-backup/$stamp"
    n=1
    while [[ -e "$candidate" || -L "$candidate" ]]; do
      candidate="$target/.team-install-backup/${stamp}-${n}"
      n=$((n + 1))
    done
    backup_dir="$candidate"
  fi
  local brel="${backup_dir#"$target"/}/$rel"
  validate_dest_rel "$brel"
  local bdst="$target/$brel"
  mkdir -p "$(dirname "$bdst")"
  cp -p "$dst" "$bdst"
}

copy_file() {
  local rel="$1"
  local dst="$target/$rel"
  if [[ -e "$dst" ]]; then
    if [[ $force -eq 0 ]]; then
      echo "omitido (ya existe): $rel"
      return 0
    fi
    backup_file "$rel"
  else
    mkdir -p "$(dirname "$dst")"
  fi
  if [[ -e "$dst" ]]; then
    rm -f -- "$dst"
  fi
  cp -p "$src/$rel" "$dst"
  echo "copiado: $rel"
}

has_team_section() {
  awk '
    function ltrim(s) { sub(/^[[:space:]]+/, "", s); return s }
    BEGIN { fence = 0; fchar = ""; flen = 0; comment = 0; found = 0 }
    {
      line = $0
      sub(/\r$/, "", line)
      out = ""
      while (length(line) > 0) {
        if (comment) {
          p = index(line, "-->")
          if (p == 0) { line = ""; break }
          line = substr(line, p + 3)
          comment = 0
          continue
        }
        p = index(line, "<!--")
        if (p == 0) { out = out line; break }
        out = out substr(line, 1, p - 1)
        line = substr(line, p + 4)
        comment = 1
      }
      line = out
      s = ltrim(line)
      if (fence) {
        if (substr(s, 1, 1) == fchar) {
          n = 0
          while (substr(s, n + 1, 1) == fchar) n++
          rest = substr(s, n + 1)
          gsub(/[[:space:]]/, "", rest)
          if (n >= flen && rest == "") {
            fence = 0
            fchar = ""
            flen = 0
          }
        }
        next
      }
      if (s ~ /^(`{3,}|~{3,})/) {
        fchar = substr(s, 1, 1)
        n = 0
        while (substr(s, n + 1, 1) == fchar) n++
        fence = 1
        flen = n
        next
      }
      if (line ~ /^ {0,3}## Flujo de equipo \(autónomo\)[ \t]*$/) found = 1
    }
    END { exit(found ? 0 : 1) }
  ' "$1"
}

files=()
while IFS= read -r f; do
  files+=("${f#"$src"/}")
done < <(
  {
    find "$src/.opencode/agents" "$src/.opencode/commands" -type f -name '*.md'
    printf '%s\n' \
      .team/README.md \
      .team/project.md \
      .team/BACKLOG.md \
      .team/requirements/.gitkeep \
      .team/requirements/REQ-template.md \
      .team/adr/.gitkeep \
      .team/adr/ADR-template.md \
      .team/qa/.gitkeep \
      .team/qa/T-NNN-qa-template.md \
      docs/bpmn/README.md \
      docs/bpmn/equipo-desarrollo-it.bpmn \
      docs/bpmn/equipo-desarrollo-it.svg \
      docs/bpmn/equipo-desarrollo-it.png \
      docs/bpmn/gen/main.go \
      docs/AGENTS-team-snippet.md \
      prompts/instalar-equipo.md \
      prompts/inicializar-equipo.md | while IFS= read -r rel; do
        printf '%s\n' "$src/$rel"
      done
  } | sort
)

# Preflight: valida todas las rutas y archivos origen antes de modificar nada.
validate_dest_rel "AGENTS.md"
validate_backup_root
for rel in "${files[@]}"; do
  validate_dest_rel "$rel"
  [[ -f "$src/$rel" && -r "$src/$rel" && ! -L "$src/$rel" ]] || fail "archivo origen ausente o no legible: $rel"
done

for rel in "${files[@]}"; do
  copy_file "$rel"
done

snippet="$src/docs/AGENTS-team-snippet.md"
agents="$target/AGENTS.md"
if [[ ! -e "$agents" ]]; then
  {
    printf '# AGENTS.md\n\n'
    cat "$snippet"
  } >"$agents"
  echo "creado: AGENTS.md (desde docs/AGENTS-team-snippet.md)"
elif ! has_team_section "$agents"; then
  backup_file "AGENTS.md"
  printf '\n' >>"$agents"
  cat "$snippet" >>"$agents"
  echo "actualizado: AGENTS.md (añadida la sección Flujo de equipo (autónomo))"
else
  echo "omitido (ya contiene Flujo de equipo (autónomo)): AGENTS.md"
fi

echo
echo "Equipo instalado en: $target"
if [[ -n "$backup_dir" ]]; then
  echo "Copia de seguridad de archivos sobrescritos o modificados: $backup_dir"
fi
echo "Siguientes pasos:"
echo "  1. Revisa $target/AGENTS.md (el snippet ya se integró automáticamente)."
echo "  2. Completa $target/.team/project.md o ejecuta $target/prompts/inicializar-equipo.md con tu agente."
echo "  3. Revisa los permisos de .opencode/agents/*.md según tu entorno y la política de aprobación."
echo "  4. Commitea .opencode/, .team/, docs/, prompts/ y AGENTS.md en el proyecto."
