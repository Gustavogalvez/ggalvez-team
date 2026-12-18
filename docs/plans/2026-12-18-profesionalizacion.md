# Profesionalización de ggalvez-team — Plan de implementación

> **Para ejecutores:** ejecutar este plan en 3 iteraciones con pruebas y correcciones. Marcar pasos con `[x]` al completarlos.

**Objetivo:** elevar el repositorio base `ggalvez-team` a calidad profesional de plantilla pública: validación reproducible, pruebas automatizadas, CI, documentación de contribución/seguridad/licencia y auditorías independientes con correcciones.

**Arquitectura:** repositorio de documentación/configuración para OpenCode. Se añade una capa de calidad sin dependencias de runtime del equipo base: `tools/validate/main.go` (Go) valida estructura, frontmatter YAML, enlaces locales, BPMN/PNG y patrones de privacidad; `tests/test-install.sh` prueba la matriz del instalador; `tests/test-bpmn.sh` verifica que el generador Go reproduce BPMN/SVG; GitHub Actions ejecuta todo en push/PR. La documentación pública se completa con README, contribución, seguridad, licencia y editorconfig.

**Stack:** Bash 5, Go 1.24+ (validador y generador BPMN), GitHub Actions, Markdown.

**Solicitud literal:** «ahora vamos a refinar el proyecto, vas a iterar unas 3 veces sobre el proyecto, donde debes hacer pruebas y ejecutar correcciones. Primero realiza un plan y luego ejecuta ese plan. Este proyecto debe ser lo más profesional posible.»

## Restricciones globales

- No introducir datos personales, credenciales, hosts internos ni rutas privadas en archivos ni historial.
- Mantener el carácter agnóstico y reutilizable del equipo base; no romper agentes, comandos, prompts, BPMN ni instalador.
- Commits en español con conventional commits; autor/committer GitHub noreply existente.
- Todo cambio debe pasar `go run ./tools/validate`, `bash tests/test-install.sh`, `bash tests/test-validate.sh` y `bash tests/test-bpmn.sh`.
- No añadir dependencias al equipo instalado en proyectos destino; solo herramientas de desarrollo del repo base.
- Las pruebas no deben tocar archivos versionados ni dejar temporales.

## Review Focus

- `scripts/init-team.sh` con destinos que ya tienen `AGENTS.md` (sin sección, con sección exacta, con texto parecido) y `--force`.
- Enlaces relativos e imágenes rotas en README y documentación tras añadir secciones.
- Frontmatter YAML inválido o comandos que apunten a agentes inexistentes.
- Desincronización entre `docs/bpmn/gen/main.go` y los artefactos BPMN/SVG versionados.
- Fugas de privacidad en nuevos archivos (correos no noreply, rutas home, IPs privadas, tokens).

---

## Iteración 1 — Infraestructura de calidad y documentación profesional

### Task 1: Validador del repositorio

**Archivos:**
- Crear: `tools/validate/main.go`, `go.mod`, `go.sum`

**Interfaz:**
- `go run ./tools/validate` devuelve 0 si todo es válido; imprime errores con ruta y motivo y devuelve 1 si falla.
- Comprueba: archivos obligatorios; frontmatter YAML de `.opencode/agents/*.md` y `.opencode/commands/*.md` (agentes con `description`, `mode` en `primary|subagent|all`, `permissions` lista; comandos con `description` y `agent` existente); enlaces relativos e imágenes existentes en Markdown; XML BPMN válido con procesos/carriles/IDs esperados; patrones de privacidad prohibidos en archivos de texto; bit ejecutable de `scripts/init-team.sh`; ausencia de `[COMPLETAR]` fuera de archivos de plantilla esperados.

- [x] Escribir el validador.
- [x] Ejecutarlo y corregir falsos positivos/negativos.
- [x] Commit.

### Task 2: Pruebas del instalador y del BPMN

**Archivos:**
- Crear: `tests/test-install.sh`
- Crear: `tests/test-bpmn.sh`

**Casos de `test-install.sh`:**
- Sin argumentos, opción desconocida, destino inexistente y destino que es archivo → fallo.
- Instalación nueva: copia agentes, comandos, `.team/`, `docs/bpmn/`, `docs/AGENTS-team-snippet.md`, `prompts/`; crea `AGENTS.md` idéntico al snippet; permisos ejecutables.
- Destino con `AGENTS.md` sin sección → conserva contenido y añade la sección una sola vez; reejecución idempotente.
- Destino con `AGENTS.md` con `### Flujo...` o mención en texto → añade el encabezado exacto `## Flujo de equipo (autónomo)`.
- Destino con sección exacta → no modifica `AGENTS.md`.
- `--force` reemplaza archivos del equipo pero conserva `AGENTS.md` propio y no duplica la sección.
- Ruta con espacios.

**Casos de `test-bpmn.sh`:**
- Copia `docs/bpmn` a temporal, ejecuta `go run gen/main.go .` y verifica que `.bpmn` y `.svg` generados son idénticos a los versionados; limpia temporales.

- [x] Escribir ambas pruebas.
- [x] Ejecutarlas y corregir el script/validador si fallan.
- [x] Commit.

### Task 3: CI y documentación profesional

**Archivos:**
- Crear: `.github/workflows/ci.yml`
- Crear: `CONTRIBUTING.md`
- Crear: `SECURITY.md`
- Crear: `LICENSE` (MIT, copyright «ggalvez-team contributors»)
- Crear: `.editorconfig`
- Modificar: `README.md` (sección de validación, estructura actualizada, contribución/seguridad/licencia, sin aumentar innecesariamente la extensión)
- Modificar: `tests/test-install.sh` si CI revela algún caso.

**Interfaz CI:** workflow `validate` en push/PR: checkout, setup-go con `go.mod`, `go mod download`, `go vet ./...`, `go run ./tools/validate`, `bash tests/test-install.sh`, `bash tests/test-validate.sh` y `bash tests/test-bpmn.sh`.

- [x] Crear CI y documentos.
- [x] Ejecutar validación completa y corregir.
- [x] Commit y push.

**Criterio de salida iteración 1:** los tres comandos de verificación pasan en local y el contenido público está completo y coherente.

---

## Iteración 2 — Auditoría independiente y correcciones

### Task 4: Auditorías en paralelo (subagentes)

Lanzar 3 subagentes de solo lectura con contexto nuevo:
1. **Coherencia documental y agnosticismo:** revisa README, `.team/`, `prompts/`, agentes, comandos; detecta contradicciones, referencias rotas, supuestos de proyecto concreto, oportunidades de claridad.
2. **Instalador, pruebas y CI:** revisa `scripts/init-team.sh`, `tests/*`, `tools/validate/main.go`, workflow; busca casos borde no cubiertos, fragilidad, falsos positivos.
3. **Seguridad y privacidad:** revisa permisos de agentes, prompt de instalación/inicialización, ausencia de secretos/datos personales en árbol e historial, riesgos de comandos destructivos.

- [x] Recoger informes y triar hallazgos (P1/P2/P3).
- [x] Aplicar correcciones P1/P2 y P3 de bajo coste.
- [x] Añadir tests de regresión para los fallos corregidos.
- [x] Ejecutar validación completa y corregir hasta verde.
- [x] Commit y push.

**Criterio de salida iteración 2:** hallazgos P1/P2 cerrados o justificados; pruebas y validador en verde.

---

## Iteración 3 — Revisión adversaria final y cierre

### Task 5: Revisión adversaria y pulido final

- [x] Ejecutar `adversarial-review` sobre los cambios de las iteraciones 1–2 con subagente independiente en solo lectura.
- [x] Triar hallazgos y corregir P1/P2 (y P3 baratos).
- [x] Ronda de cierre acotada a hallazgos previos (máximo una).
- [x] Ejecutar de nuevo los tres comandos de verificación y comprobar `git status`, historial limpio y privacidad.
- [x] Commit final y push a `main`.

**Criterio de salida iteración 3:** veredicto `APTO` (o reservas justificadas), CI/validaciones en verde, repositorio remoto actualizado y sin datos personales.
