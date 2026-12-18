#!/usr/bin/env bash
# Pruebas del instalador scripts/init-team.sh.
set -euo pipefail

repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
install="$repo/scripts/init-team.sh"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

run_fail() {
  if "$@" >/dev/null 2>&1; then
    fail "el comando debió fallar: $*"
  fi
}

assert_file() {
  [[ -f "$1" ]] || fail "falta archivo: $1"
}

assert_line_count() {
  local file="$1" pattern="$2" expected="$3" actual
  actual="$(grep -cE "$pattern" "$file" || true)"
  [[ "$actual" == "$expected" ]] || fail "$file: se esperaban $expected líneas '$pattern', hay $actual"
}

assert_copy_tree() {
  local dest="$1" rel src_file
  while IFS= read -r src_file; do
    rel="${src_file#"$repo"/}"
    assert_file "$dest/$rel"
    cmp -s "$src_file" "$dest/$rel" || fail "contenido distinto tras instalar: $rel"
  done < <(
    find "$repo/.opencode" "$repo/.team" "$repo/docs/bpmn" "$repo/docs/AGENTS-team-snippet.md" "$repo/prompts" \
      -type f | sort
  )
}

# 1. Argumentos y destinos inválidos
run_fail bash "$install"
run_fail bash "$install" "$tmp/no-existe"
touch "$tmp/archivo"
run_fail bash "$install" "$tmp/archivo"
mkdir -p "$tmp/opciones"
run_fail bash "$install" "$tmp/opciones" --invalida
run_fail bash "$install" "$tmp/opciones" --force extra

# 2. Instalación limpia: todos los archivos del kit, contenido idéntico y AGENTS.md
fresh="$tmp/proyecto limpio"
mkdir -p "$fresh"
bash "$install" "$fresh" >/dev/null
assert_copy_tree "$fresh"
for keep in .team/requirements/.gitkeep .team/adr/.gitkeep .team/qa/.gitkeep; do
  assert_file "$fresh/$keep"
done
grep -q '^# AGENTS\.md$' "$fresh/AGENTS.md" || fail "AGENTS.md nuevo sin encabezado H1"
grep -q '^## Flujo de equipo (autónomo)$' "$fresh/AGENTS.md" || fail "AGENTS.md nuevo sin sección del equipo"
assert_line_count "$fresh/AGENTS.md" '^## Flujo de equipo \(autónomo\)$' 1

# 3. Idempotencia sin --force: preserva archivos personalizados
echo "# project personalizado" > "$fresh/.team/project.md"
echo "# agente personalizado" > "$fresh/.opencode/agents/scrum.md"
echo "# AGENTS propio" > "$fresh/AGENTS.md"
out="$(bash "$install" "$fresh")"
grep -q "omitido (ya existe): .team/project.md" <<<"$out" || fail "no omitió project.md existente"
grep -q "omitido (ya existe): .opencode/agents/scrum.md" <<<"$out" || fail "no omitió agente existente"
grep -q '^# project personalizado$' "$fresh/.team/project.md" || fail "sobrescribió project.md sin --force"
grep -q '^# agente personalizado$' "$fresh/.opencode/agents/scrum.md" || fail "sobrescribió agente sin --force"
assert_line_count "$fresh/AGENTS.md" '^## Flujo de equipo \(autónomo\)$' 1

# 4. AGENTS.md existente sin sección: conserva prefijo y añade una vez
existing="$tmp/existing"
mkdir -p "$existing"
printf '# Proyecto\n\nContenido previo sin salto final' > "$existing/AGENTS.md"
bash "$install" "$existing" >/dev/null
grep -q '^# Proyecto$' "$existing/AGENTS.md" || fail "perdió contenido previo de AGENTS.md"
grep -q '^Contenido previo sin salto final$' "$existing/AGENTS.md" || fail "perdió texto previo de AGENTS.md"
assert_line_count "$existing/AGENTS.md" '^## Flujo de equipo \(autónomo\)$' 1
agents_backup="$(find "$existing/.team-install-backup" -name 'AGENTS.md' -type f | head -n1)"
[[ -n "$agents_backup" ]] || fail "no respaldó AGENTS.md existente antes de añadir la sección"
grep -q '^# Proyecto$' "$agents_backup" || fail "backup de AGENTS.md sin el contenido previo"
bash "$install" "$existing" >/dev/null
assert_line_count "$existing/AGENTS.md" '^## Flujo de equipo \(autónomo\)$' 1

# 5. Detección exacta: encabezado de nivel 3, mención en texto o fence no cuentan
falsepos="$tmp/falsepos"
mkdir -p "$falsepos"
cat > "$falsepos/AGENTS.md" <<'EOF'
# Proyecto

### Flujo de equipo (autónomo)

Recuerda añadir ## Flujo de equipo (autónomo) más adelante.

```md
## Flujo de equipo (autónomo)
```
EOF
bash "$install" "$falsepos" >/dev/null
assert_line_count "$falsepos/AGENTS.md" '^## Flujo de equipo \(autónomo\)$' 2

# 5b. Encabezado indentado 4 espacios no cuenta (es bloque de código CommonMark)
indented="$tmp/indented"
mkdir -p "$indented"
printf '# Proyecto\n\n    ## Flujo de equipo (autónomo)\n' > "$indented/AGENTS.md"
out="$(bash "$install" "$indented")"
grep -q 'actualizado: AGENTS.md' <<<"$out" || fail "encabezado con 4 espacios no debe contar como sección real"
assert_line_count "$indented/AGENTS.md" '^## Flujo de equipo \(autónomo\)$' 1

# 5c. CRLF: se reconoce la sección existente sin duplicar
crlf="$tmp/crlf"
mkdir -p "$crlf"
printf '# Proyecto\r\n\r\n## Flujo de equipo (autónomo)\r\n\r\nYa.\r\n' > "$crlf/AGENTS.md"
cp "$crlf/AGENTS.md" "$tmp/crlf.before"
out="$(bash "$install" "$crlf")"
grep -q 'omitido (ya contiene Flujo de equipo (autónomo)): AGENTS.md' <<<"$out" || fail "no reconoció encabezado con CRLF"
cmp -s "$crlf/AGENTS.md" "$tmp/crlf.before" || fail "modificó AGENTS.md con sección CRLF existente"

# 5d. Comentario HTML en la misma línea cerrado antes del encabezado
inline_comment="$tmp/inline-comment"
mkdir -p "$inline_comment"
printf '<!-- nota --> ## Flujo de equipo (autónomo)\n' > "$inline_comment/AGENTS.md"
out="$(bash "$install" "$inline_comment")"
grep -q 'omitido (ya contiene Flujo de equipo (autónomo)): AGENTS.md' <<<"$out" || fail "no reconoció encabezado tras comentario HTML en la misma línea"

# 5e. El snippet instalado sale del repo base, no de una copia personalizada en destino
custom_snippet="$tmp/custom-snippet"
mkdir -p "$custom_snippet/docs"
printf 'CUSTOM SNIPPET\n' > "$custom_snippet/docs/AGENTS-team-snippet.md"
bash "$install" "$custom_snippet" >/dev/null
grep -q '^## Flujo de equipo (autónomo)$' "$custom_snippet/AGENTS.md" || fail "AGENTS.md no usó el snippet del repo base"
if grep -q 'CUSTOM SNIPPET' "$custom_snippet/AGENTS.md"; then
  fail "AGENTS.md usó el snippet personalizado del destino en vez del repo base"
fi

# 6. Sección ya presente: AGENTS.md intacto
present="$tmp/present"
mkdir -p "$present"
printf '# Proyecto\n\n## Flujo de equipo (autónomo)\n\nYa integrado.\n' > "$present/AGENTS.md"
cp "$present/AGENTS.md" "$tmp/present.before"
bash "$install" "$present" >/dev/null
cmp -s "$present/AGENTS.md" "$tmp/present.before" || fail "modificó AGENTS.md que ya tenía la sección"

# 7. --force reemplaza archivos del equipo con backup, conserva AGENTS.md propio
forced="$tmp/force"
mkdir -p "$forced"
bash "$install" "$forced" >/dev/null
echo "# custom" > "$forced/.team/project.md"
echo "# agente custom" > "$forced/.opencode/agents/scrum.md"
echo "# Mi AGENTS" > "$forced/AGENTS.md"
out="$(bash "$install" "$forced" --force)"
cmp -s "$forced/.team/project.md" "$repo/.team/project.md" || fail "--force no restauró project.md"
cmp -s "$forced/.opencode/agents/scrum.md" "$repo/.opencode/agents/scrum.md" || fail "--force no restauró agente"
grep -q '^# Mi AGENTS$' "$forced/AGENTS.md" || fail "--force pisó AGENTS.md propio"
assert_line_count "$forced/AGENTS.md" '^## Flujo de equipo \(autónomo\)$' 1
backup_root="$forced/.team-install-backup"
[[ -d "$backup_root" ]] || fail "--force no creó copia de seguridad"
backup_file="$(find "$backup_root" -path '*/.team/project.md' -type f | head -n1)"
[[ -n "$backup_file" ]] || fail "backup sin .team/project.md"
grep -q '^# custom$' "$backup_file" || fail "backup no conserva el contenido original"
agents_backup="$(find "$backup_root" -name 'AGENTS.md' -type f | head -n1)"
[[ -n "$agents_backup" ]] || fail "backup sin AGENTS.md antes de modificarlo"
grep -q '^# Mi AGENTS$' "$agents_backup" || fail "backup de AGENTS.md no conserva el contenido original"
grep -q 'Copia de seguridad' <<<"$out" || fail "no informó de la copia de seguridad"

# 8. Escritura fuera del destino vía symlinks y conflictos de tipo
outside="$tmp/outside"
mkdir -p "$outside"
victim="$outside/outside.md"
echo "original" > "$victim"
symlinked="$tmp/symlinked"
mkdir -p "$symlinked/.team"
ln -s "$victim" "$symlinked/.team/project.md"
run_fail bash "$install" "$symlinked" --force
[[ "$(cat "$victim")" == "original" ]] || fail "--force escribió a través de un symlink de archivo"

symdir="$tmp/symdir"
mkdir -p "$symdir" "$outside/dir"
ln -s "$outside/dir" "$symdir/.team"
run_fail bash "$install" "$symdir"
[[ -z "$(ls -A "$outside/dir")" ]] || fail "escribió fuera del destino a través de un symlink de directorio"

agents_sym="$tmp/agents-sym"
mkdir -p "$agents_sym"
ln -s "$victim" "$agents_sym/AGENTS.md"
run_fail bash "$install" "$agents_sym"
[[ "$(cat "$victim")" == "original" ]] || fail "escribió a través de symlink AGENTS.md"

conflict="$tmp/conflict"
mkdir -p "$conflict/AGENTS.md"
run_fail bash "$install" "$conflict"

# 9. Fences anidados y comentarios HTML no cuentan como sección existente
nested="$tmp/nested"
mkdir -p "$nested"
cat > "$nested/AGENTS.md" <<'EOF'
# Proyecto

````md
```
## Flujo de equipo (autónomo)
```
````

<!--
## Flujo de equipo (autónomo)
-->
EOF
out="$(bash "$install" "$nested")"
grep -q 'actualizado: AGENTS.md' <<<"$out" || fail "no detectó sección dentro de fence/comentario HTML"

# 10. Backup no puede escapar por symlink
symbackup="$tmp/symbackup"
outside_backup="$tmp/outside-backup"
mkdir -p "$symbackup" "$outside_backup"
bash "$install" "$symbackup" >/dev/null
echo "# custom" > "$symbackup/.team/project.md"
ln -s "$outside_backup" "$symbackup/.team-install-backup"
run_fail bash "$install" "$symbackup" --force
[[ -z "$(ls -A "$outside_backup")" ]] || fail "el backup escribió fuera del destino vía symlink"

# 11. Preflight: un conflicto tardío no deja instalación parcial
preflight="$tmp/preflight"
mkdir -p "$preflight/.team/project.md"
run_fail bash "$install" "$preflight"
[[ ! -e "$preflight/.opencode/agents/scrum.md" ]] || fail "preflight dejó archivos copiados a medias"

preflight2="$tmp/preflight-backup"
outside_backup2="$tmp/outside-backup2"
mkdir -p "$preflight2" "$outside_backup2"
printf '# AGENTS previo\n' > "$preflight2/AGENTS.md"
ln -s "$outside_backup2" "$preflight2/.team-install-backup"
run_fail bash "$install" "$preflight2"
[[ ! -e "$preflight2/.opencode/agents/scrum.md" ]] || fail "preflight de backup dejó archivos copiados a medias"
[[ -z "$(ls -A "$outside_backup2")" ]] || fail "preflight de backup escribió fuera del destino"

# 12. El destino no puede ser el propio repositorio base
run_fail bash "$install" "$repo" --force

echo "OK: pruebas del instalador superadas"
