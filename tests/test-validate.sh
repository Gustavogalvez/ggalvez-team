#!/usr/bin/env bash
# Pruebas de regresión del validador Go tools/validate.
set -euo pipefail

repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
command -v go >/dev/null 2>&1 || {
  echo "FAIL: se requiere Go para compilar el validador" >&2
  exit 1
}
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
bin="$tmp/validate"
(cd "$repo" && go build -o "$bin" ./tools/validate)
copy="$tmp/repo"

fresh() {
  rm -rf "$copy"
  mkdir -p "$copy"
  cp -R "$repo/." "$copy/"
  rm -rf "$copy/.git"
}

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

expect_ok() {
  local label="$1"
  if ! (cd "$copy" && "$bin" >/dev/null 2>&1); then
    fail "el validador debió pasar: $label"
  fi
}

expect_fail() {
  local label="$1"
  if (cd "$copy" && "$bin" >/dev/null 2>&1); then
    fail "el validador debió fallar: $label"
  fi
}

fresh
expect_ok "copia base"

# Estructura obligatoria
fresh
rm "$copy/docs/bpmn/equipo-desarrollo-it.bpmn"
expect_fail "falta BPMN"

fresh
rm "$copy/.opencode/agents/analyst.md"
expect_fail "falta agente"

fresh
rm "$copy/.opencode/commands/requerimiento.md"
expect_fail "falta comando"

# Enlaces Markdown
fresh
printf '\n[roto](no-existe.md)\n' >>"$copy/.opencode/agents/scrum.md"
expect_fail "enlace roto en agente"

fresh
cat >>"$copy/CONTRIBUTING.md" <<'EOF'

<!-- [roto en comentario](no-existe.md) -->

~~~md
[roto en fence tilde](no-existe-2.md)
~~~
EOF
expect_ok "enlaces en comentario y fence tilde se ignoran"

# Privacidad: casos que deben fallar
fresh
printf 'ruta: %s%s\n' '/home/' 'alguien/proyecto' >"$copy/docs/privacidad.md"
expect_fail "ruta home"

fresh
printf 'ruta: %s%s\n' '/root/' '.ssh/id_rsa' >"$copy/docs/privacidad.md"
expect_fail "ruta root"

fresh
printf 'ip: %s%s\n' '192.168' '.10.20' >"$copy/docs/privacidad.md"
expect_fail "IP privada"

fresh
token="$(printf 'a%.0s' {1..24})"
printf '%s%s\n' 'glpat-' "$token" >"$copy/docs/privacidad.md"
expect_fail "token GitLab"

fresh
printf 'password = %s\n' '"hunter2"' >"$copy/docs/privacidad.md"
expect_fail "secreto asignado"

# Privacidad: casos permitidos
fresh
cat >"$copy/docs/privacidad-ok.md" <<'EOF'
clon: git@github.com:org/repo.git
correo: seguro@example.org
url: ssh://git@github.com/org/repo.git
EOF
expect_ok "git@ y dominios de ejemplo permitidos"

# Plantilla project.md sin placeholders
fresh
perl -0777 -pi -e 's/\[COMPLETAR/[X/g' "$copy/.team/project.md"
expect_fail "project.md sin marcadores [COMPLETAR"

# Frontmatter con cierre --- al final sin salto de línea
fresh
perl -0777 -pi -e 's/\n\z//' "$copy/.opencode/agents/analyst.md"
expect_ok "frontmatter con cierre --- sin salto final"

# Permisos peligrosos en scrum
fresh
perl -0777 -pi -e 's/(resource: "gh pr comment\*"\n    effect: )deny/${1}allow/' "$copy/.opencode/agents/scrum.md"
expect_fail "scrum con allow gh pr comment"

fresh
perl -0777 -pi -e 's/  - action: default_github_push_files\n    resource: "\*"\n    effect: deny\n//' "$copy/.opencode/agents/analyst.md"
expect_fail "rol solo lectura sin deny de push_files"

# Política de aprobación documentada
fresh
perl -0777 -pi -e 's/REQUEST_CHANGES \(misma-cuenta-fallback\)/REQUEST_CHANGES/g' "$copy/README.md"
expect_fail "README sin marcador de rechazo fallback"

# BPMN inválido y PNG vacío
fresh
printf '<broken' >"$copy/docs/bpmn/equipo-desarrollo-it.bpmn"
expect_fail "BPMN inválido"

fresh
: >"$copy/docs/bpmn/equipo-desarrollo-it.png"
expect_fail "PNG vacío"

fresh
printf 'basura' >>"$copy/docs/bpmn/equipo-desarrollo-it.png"
expect_fail "PNG con bytes tras IEND"

# Permisos: denies faltantes y allow conflictivo
fresh
perl -0777 -pi -e 's/  - action: default_github_delete_file\n    resource: "\*"\n    effect: deny\n//' "$copy/.opencode/agents/dev.md"
expect_fail "dev sin deny delete_file"

fresh
perl -0777 -pi -e 's/(  - action: shell\n    resource: "\*"\n    effect: )deny/${1}allow/' "$copy/.opencode/agents/analyst.md"
expect_fail "analyst con allow shell *"

# Markdown: fence anidado con backticks de 4, enlace de referencia y título con comillas simples
fresh
cat >>"$copy/CONTRIBUTING.md" <<'EOF'

````md
```
[roto dentro de fence anidado](no-existe.md)
```
````

<!-- [roto en comentario](no-existe-3.md) -->

```md
[definicion-falsa]: no-existe-def.md
```
EOF
expect_ok "fence anidado y definición de referencia en código/comentario ignorados"

fresh
printf '\n[roto][referencia-inexistente]\n' >>"$copy/CONTRIBUTING.md"
expect_fail "referencia Markdown rota"

fresh
printf '\n[roto][]\n' >>"$copy/CONTRIBUTING.md"
expect_fail "referencia colapsada rota"

fresh
printf "\n[roto](no-existe.md 'titulo')\n" >>"$copy/CONTRIBUTING.md"
expect_fail "enlace con título entre comillas simples"

# Privacidad: secreto sin comillas y extensión no listada
fresh
printf '%s%s\n' 'API_KEY=' 'abcdef12345678' >"$copy/docs/privacidad.md"
expect_fail "secreto sin comillas"

fresh
printf 'ruta: %s%s\n' '/home/' 'alguien/proyecto' >"$copy/docs/archivo.conf"
expect_fail "ruta home en extensión no listada"

# Historial Git: correo personal en autor/committer
fresh
git -C "$copy" init -q
git -C "$copy" add -A
correo="personal@"
correo="${correo}gmail.com"
git -C "$copy" -c user.name=Test -c user.email="$correo" commit -qm init
expect_fail "historial con correo personal"

fresh
git -C "$copy" init -q
git -C "$copy" add -A
git -C "$copy" -c user.name=Test -c user.email="123+test@users.noreply.github.com" commit -qm init
expect_ok "historial con correo noreply"

# Historial: committer noreply@github.com (merge de GitHub) permitido
fresh
git -C "$copy" init -q
git -C "$copy" add -A
git -C "$copy" -c user.name=GitHub -c user.email="noreply@github.com" commit -qm merge
expect_ok "historial con noreply@github.com"

# Historial: correo personal en mensaje de commit
fresh
git -C "$copy" init -q
git -C "$copy" add -A
git -C "$copy" -c user.name=Test -c user.email="123+test@users.noreply.github.com" commit -qm init
correo="alguien@"
correo="${correo}gmail.com"
git -C "$copy" -c user.name=Test -c user.email="123+test@users.noreply.github.com" commit --allow-empty -qm "contacto $correo"
expect_fail "correo personal en mensaje de commit"

# CI debe clonar historial completo y verificar módulos
fresh
perl -0777 -pi -e 's/^\s*fetch-depth: 0\n//m' "$copy/.github/workflows/ci.yml"
expect_fail "CI sin fetch-depth: 0"

# Permisos: nuevos denies MCP y edición de configuración en dev
fresh
perl -0777 -pi -e 's/  - action: default_github_add_issue_comment\n    resource: "\*"\n    effect: deny\n//' "$copy/.opencode/agents/analyst.md"
expect_fail "analyst sin deny add_issue_comment"

fresh
perl -0777 -pi -e 's/  - action: edit\n    resource: "\.opencode\/\*\*"\n    effect: deny\n//' "$copy/.opencode/agents/dev.md"
expect_fail "dev sin deny edit .opencode/**"

fresh
perl -0777 -pi -e 's/  - action: shell\n    resource: "\*"\n    effect: deny\n//' "$copy/.opencode/agents/qa.md"
expect_fail "qa sin deny global de shell"

fresh
perl -0777 -pi -e 's/  - action: question\n    resource: "\*"\n    effect: deny\n//' "$copy/.opencode/agents/ux.md"
expect_fail "ux sin deny question"

fresh
perl -0777 -pi -e 's/mode: primary/mode: all/' "$copy/.opencode/agents/scrum.md"
expect_fail "mode inesperado en scrum"

fresh
perl -0777 -pi -e 's/  - action: subagent\n    resource: "devops"\n    effect: allow\n//' "$copy/.opencode/agents/scrum.md"
expect_fail "scrum sin subagente devops permitido"

fresh
perl -0777 -pi -e 's/  - action: shell\n    resource: "git diff\*--output\*"\n    effect: deny\n//' "$copy/.opencode/agents/scrum.md"
expect_fail "scrum sin deny git diff --output"

# Markdown: destino entre ángulos, paréntesis balanceados, backticks anidados
fresh
printf '\n[roto](<no-existe.md>)\n' >>"$copy/CONTRIBUTING.md"
expect_fail "enlace roto con destino entre ángulos"

fresh
printf 'existente\n' >"$copy/docs/archivo(1).md"
printf '\n[ok](docs/archivo(1).md)\n' >>"$copy/CONTRIBUTING.md"
expect_ok "enlace con paréntesis balanceados"

fresh
printf '\n`` `code` [roto](no-existe.md) ``\n' >>"$copy/CONTRIBUTING.md"
expect_ok "code span con doble backtick ignorado"

# Binario con NUL no permitido fuera del PNG validado
fresh
printf 'bin\0ario' >"$copy/docs/archivo.bin"
expect_fail "archivo binario con NUL no permitido"

# BPMN: namespace incorrecto
fresh
perl -0777 -pi -e 's/xmlns:bpmn="http:\/\/www\.omg\.org\/spec\/BPMN\/20100524\/MODEL"/xmlns:bpmn="urn:falsa"/' "$copy/docs/bpmn/equipo-desarrollo-it.bpmn"
expect_fail "BPMN con namespace incorrecto"

# Privacidad: ruta Windows con doble barra invertida
fresh
printf 'ruta: %s%s\n' 'C:' '\\Users\\alice\\doc' >"$copy/docs/privacidad.md"
expect_fail "ruta Windows con doble barra"

# Frontmatter: subagent null no es booleano
fresh
perl -0777 -pi -e 's/agent: scrum\n/agent: scrum\nsubagent: null\n/' "$copy/.opencode/commands/requerimiento.md"
expect_fail "subagent null"

# Markdown: enlace a symlink que escapa del repo
fresh
printf 'fuera\n' >"$tmp/fuera.txt"
ln -s "$tmp/fuera.txt" "$copy/docs/enlace-externo.md"
printf '\n[ver](docs/enlace-externo.md)\n' >>"$copy/CONTRIBUTING.md"
expect_fail "enlace Markdown a symlink fuera del repo"
out="$(cd "$copy" && "$bin" 2>&1 || true)"
grep -q "enlace fuera del repo" <<<"$out" || fail "el caso de symlink debió fallar por escape del repo, no por enlace roto"

echo "OK: pruebas del validador superadas"
