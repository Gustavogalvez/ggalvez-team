# Perfil del proyecto — plantilla

> **Rellena este archivo al adoptar el equipo en un proyecto.** Los agentes leen
> este perfil como fuente de verdad para reglas técnicas, diseño, verificación y
> git. Sustituye los `[COMPLETAR]` y borra las notas que no apliquen.

## Identidad y documentos

- **Proyecto:** [COMPLETAR: nombre]
- **Descripción breve:** [COMPLETAR: una o dos líneas]
- **Documentos rectores:** [COMPLETAR: p. ej. `README.md`, `AGENTS.md`,
  `HANDOFF.md`; borra los que no existan]
- **Idioma de trabajo:** español (código, tests, documentación y mensajes de UI
  en español salvo que se indique otra cosa)

## Stack y arquitectura

- **Lenguaje / framework:** [COMPLETAR: p. ej. Go 1.24 + net/http;
  o «Rust + Axum»]
- **Módulos o carpetas clave:** [COMPLETAR: p. ej. `src/domain`,
  `src/application`, `src/ui`, `tests/`]
- **Decisiones que no se deshacen:** [COMPLETAR: archivo donde viven; p. ej.
  `HANDOFF.md` o `docs/adr/`, o «ninguna todavía»]
- **Dependencias:** [COMPLETAR: política; p. ej. «no añadir dependencias sin
  acuerdo del PM»]

## Guía de diseño / UX

- **Aplica superficie visible:** [COMPLETAR: sí/no; por defecto sí si el
  requerimiento toca UI]
- **Guía o design system:** [COMPLETAR: p. ej. «Material Design 3 Expressive
  con `@paquete/design-system` X.Y.Z: clases `m3-*`, tokens, behaviors; CSS
  Modules solo para layout» o «No aplica»]
- **Reglas obligatorias de UI/UX:** [COMPLETAR: componentes permitidos, tokens,
  temas, paletas, accesibilidad, estados, recursos externos/CSP, etc., o «No
  aplica»]
- **Skills opcionales recomendadas:** [COMPLETAR: p. ej. `m3-expressive`,
  `better-accessibility`, `frontend`; o «ninguna»]

## Verificación y ejecución

- **Entorno:** [COMPLETAR: p. ej. «Docker rootless (DOCKER_HOST ya exportado)»
  o «local con herramientas instaladas en el host»]
- **Comando de verificación (check):** [COMPLETAR: comando exacto, p. ej.
  `docker run --rm -v "$PWD":/app -v mi-proyecto_node_modules:/app/node_modules
  -w /app mi-imagen:dev npm run check` o `pytest -q`]
- **Qué cubre el check:** [COMPLETAR: p. ej. typecheck + tests + lint]
- **Reglas del entorno:** [COMPLETAR: p. ej. «no uses `docker compose down/up`
  desde tareas de desarrollo», «no instales dependencias», o «ninguna»]
- **Rutas que nunca se editan a mano:** [COMPLETAR: p. ej. `node_modules/`,
  `dist/`]
- **Comandos permitidos a `qa` y `reviewer`:** [COMPLETAR: además de las
  lecturas git ya permitidas en sus agentes, añade aquí el comando de check
  exacto y amplía su allowlist de `shell` en `.opencode/agents/qa.md` y
  `reviewer.md`; mantienen `shell "*" deny` por defecto]
- **Verificaciones adicionales específicas:** [COMPLETAR: build, migraciones,
  e2e, revisión manual, o «ninguna»]

## Git, ramas y PR

- **Rama base:** `main` [COMPLETAR si es otra]
- **Patrón de rama de tarea:** `task/T-NNN`
- **Worktree:** usa la ruta devuelta por `opencode.worktree_create` (patrón de
  nombre `req-NNN-<slug>`); si usas otra utilidad, documenta aquí el comando y
  la ruta. No fijes una ruta por defecto en `scrum.md`.
- **Push y merge:** solo `scrum` hace push de ramas `task/*` y fusiona tras
  una aprobación válida según la política de aprobación de este archivo
  (`APPROVE` formal o `misma-cuenta-fallback`); prohibido push directo a la base
  y force-push
- **Commits:** en español con conventional commits (`feat:`, `fix:`, `test:`,
  `docs:`, `refactor:`…)
- **Proveedor Git (GitHub/GitLab/Bitbucket/otro) y herramientas:** [COMPLETAR:
  p. ej. «GitHub con MCP `default_github` + `gh`», «GitLab con `glab`», etc.]
- **Revisión y checks remotos:** [COMPLETAR: PR o MR, checks obligatorios,
  política de merge]
- **Método de merge:** [COMPLETAR: merge commit (recomendado y compatible con
  `git branch -d task/*`), o squash/rebase (en ese caso autoriza
  `git branch -D task/*` en `.opencode/agents/scrum.md` tras verificar el PR
  fusionado)]
- **Política de aprobación / identidad revisora:** [COMPLETAR: `cuenta-distinta`
  (recomendada: `reviewer` usa una cuenta/token distinto al que crea y pushea
  PR/MR) o `misma-cuenta-fallback` (una sola cuenta: el proveedor rechaza el
  `APPROVE`/`REQUEST_CHANGES` formal del autor; `reviewer` deja un comentario
  de review evento `COMMENT` o un comentario del PR con
  `VEREDICTO: APPROVE (misma-cuenta-fallback)` y `HEAD: <sha-completo>`, o con
  `VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` y `HEAD: <sha-completo>`
  para rechazos; no debe haber branch protection que exija review formal
  aprobada). El fallback con una sola cuenta es un control de proceso, no una
  separación técnica de identidades; se recomienda `cuenta-distinta`]
- **Identidad que crea/pushea PR/MR:** [COMPLETAR: cuenta, bot o usuario]
- **Identidad revisora:** [COMPLETAR: cuenta, bot o usuario; si coincide con la
  anterior, indica `misma-cuenta-fallback` o cambia a una identidad distinta]
- **Branch protection:** [COMPLETAR: checks/reglas obligatorias; con
  `misma-cuenta-fallback` no puede exigir review formal aprobada]

## Integraciones y herramientas conectadas

- **Integraciones activas:** [COMPLETAR: GitHub/GitLab, Jira, Trello, Linear,
  Slack/Teams/Discord, correo, observabilidad, despliegue u otras; o «ninguna»]
- **Uso y acciones permitidas por integración:** [COMPLETAR: p. ej. «Jira: leer
  y comentar issues; no cambiar estados»; o «no aplica»]
- **Acciones prohibidas / datos que no se comparten:** [COMPLETAR: qué no se
  envía ni comparte con cada integración]
- **Variables de entorno necesarias (solo nombres, sin valores):** [COMPLETAR;
  nunca escribir secretos en el repo]
- **Notificaciones:** [COMPLETAR: canal y evento, o «no aplica»]

## Operación del equipo

- **Roles activos:** [COMPLETAR: por defecto `scrum`, `analyst`, `architect`,
  `ux`, `dev`, `qa`, `reviewer`, `devops`; retira o marca opcionales los que no
  apliquen]
- **Roles inactivos / opcionales:** [COMPLETAR: p. ej. `ux` si no hay UI,
  `devops` si no hay despliegue; o «ninguno»]
- **Máximo de subagentes/trabajos activos:** [COMPLETAR: p. ej. 4 subagentes
  en paralelo además de `scrum`, que coordina]
- **Flujo de equipo:** el de `.team/README.md` y `.opencode/agents/*.md`
- **Artefactos:** `.team/requirements/REQ-NNN-<slug>.md`,
  `.team/adr/NNNN-<slug>.md`, `.team/qa/`, `.team/BACKLOG.md`
- **Estados del backlog:** `Pendiente`, `En curso`, `En revisión`, `Hecho`,
  `Bloqueado`, `Descartado`
- **Excepciones y reglas especiales del proyecto:** [COMPLETAR: tareas fuera
  de git, reglas especiales o responsables por rol (sin datos personales), o
  «ninguna»]

## Despliegue y operación (DevOps/SRE)

- **¿Aplica despliegue en este proyecto?:** [COMPLETAR: sí/no; si no, `devops`
  solo interviene si el requerimiento toca infraestructura]
- **Estrategia de despliegue:** [COMPLETAR: p. ej. blue/green, rolling,
  reemplazo de contenedor, publicación de paquete; o «no aplica»]
- **Prerrequisitos y autorizaciones:** [COMPLETAR: quién puede desplegar, qué
  entornos existen, qué acciones están prohibidas; o «no aplica»]
- **Verificación de salud / monitoreo:** [COMPLETAR: comandos o URLs de health
  check, métricas/logs a revisar; o «no aplica»]
- **Rollback / hotfix:** [COMPLETAR: procedimiento y criterio para activarlo; o
  «no aplica»]
- **Permisos de ejecución de `devops`:** [COMPLETAR: comandos concretos que
  autorizas a `devops` (health checks, monitoreo, despliegue, rollback), o «solo
  lectura/planificación». Si autorizas ejecución, amplía de forma acotada los
  permisos de `.opencode/agents/devops.md` para incluir esos comandos; `scrum`
  no ejecuta operaciones.]
