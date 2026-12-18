# Equipo OpenCode — flujo autónomo

Equipo autónomo de agentes: el PM **solo escribe el requerimiento** y el equipo
completa análisis, implementación, QA, PR, revisión, merge, actualización del
backlog y limpieza sin más pasos manuales.

Esta es la base agnóstica del equipo. Todo lo específico del proyecto (stack,
guía de diseño/UX, comando de verificación, entorno, rutas prohibidas y reglas
de git) se consulta en **`.team/project.md`**. Si `project.md` aún tiene
`[COMPLETAR...]`, el equipo debe detenerse y reportar el bloqueo en vez de
inventar reglas.

## Roles

| Rol | Agente | Modo | Escritura | Cuándo |
|---|---|---|---|---|
| Project Manager / Scrum autónomo | `scrum` | primary | `.team/` y rama/worktree vía Git/PR | Orquesta el ciclo completo desde `/requerimiento` hasta el merge |
| Business Analyst | `analyst` | subagent | no | Traduce el requerimiento a reglas y criterios verificables |
| Tech Lead / Arquitectura | `architect` | subagent | no | Enfoque técnico, estándares, riesgos, pruebas y ADR |
| UX/UI | `ux` | subagent | no | Solo requerimientos con superficie visible; aplica la guía declarada en `project.md` |
| Desarrollo | `dev` | all | sí (worktree preparado por `scrum`) | Implementa las tareas del backlog |
| QA / SDET | `qa` | all | no | Revisa el diff, ejecuta verificaciones y reporta hallazgos |
| Revisor de PR | `reviewer` | all | no (solo review/voto en Git) | Valida el PR abierto, alcance, guía de diseño y pruebas; aprueba (formal o `misma-cuenta-fallback` según `project.md`) o solicita cambios |
| DevOps / SRE | `devops` | subagent | no | Opcional: requerimientos con despliegue, infraestructura u operación; propone y verifica despliegue, salud, monitoreo y rollback según `project.md` |

Definiciones en `.opencode/agents/*.md`. Los subagentes tienen contexto limpio y
devuelven su informe al coordinador; no se hablan entre ellos por chat.

## Flujo autónomo

1. **PM escribe el requerimiento** (único paso humano): `/requerimiento <texto>`
   en la TUI o `opencode run --agent scrum "Requerimiento: ..."`. No hay
   revisión ni aprobación manual posterior.
2. **Análisis:** `scrum` lanza en paralelo a `analyst`, `architect` y, si el
   requerimiento tiene superficie visible, a `ux`; si toca despliegue,
   infraestructura o producción, añade a `devops`. Resuelve las dudas con la
   recomendación más segura y reversible, y las registra como
   decisiones/supuestos del equipo en el REQ; no pregunta al PM.
3. **Preparación:** `scrum` crea un worktree `req-NNN-<slug>` desde la rama base
   de `project.md` (por defecto `main`), crea la rama `task/T-NNN`, mueve su
   sesión al worktree y escribe en `.team/` el REQ, el BACKLOG (tareas `T-NNN`
   en `En curso`) y el ADR si aplica. Commitea solo `.team/` para que el resto de
   roles lo vea.
4. **Implementación y QA (bucle):** `dev` implementa en el worktree/rama y
   commitea; `qa` revisa y ejecuta el comando de verificación definido en
   `.team/project.md`. Si hay P1/P2, `dev` corrige y se repite QA (máximo 3
   ciclos). Con QA conforme, `scrum` archiva el informe final en
   `.team/qa/T-NNN-qa.md`.
5. **PR:** con QA conforme, `scrum` actualiza `.team/BACKLOG.md` a `En
   revisión`, commitea (incluido el informe QA), hace push solo de la rama
   `task/T-NNN` y abre el PR contra la rama base en GitHub con el REQ/T, alcance
   y evidencias de QA.
6. **Revisión de PR (bucle):** `scrum` lanza a `reviewer`, que valida el head
   exacto del PR, alcance, conformidad con la guía del proyecto, pruebas y
   documentación, y deja el veredicto según la política de aprobación de
   `.team/project.md`: `APPROVE` o `REQUEST_CHANGES` formal (identidad revisora
   distinta) o, solo con `misma-cuenta-fallback`, comentario de review (evento
   `COMMENT`) o comentario del PR con
   `VEREDICTO: APPROVE (misma-cuenta-fallback)` o
   `VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` y
   `HEAD: <sha-completo>` cuando el proveedor rechaza la acción propia.
   Si pide cambios, `scrum` marca `En curso`, repite dev/QA y hace push a la
   misma rama (sin abrir otro PR); tras QA vuelve a `En revisión` y reinvoca a
   `reviewer` con el mismo PR (máximo 3 rondas).
7. **Merge:** tras la aprobación válida de `reviewer` sobre el head actual
   según `.team/project.md` (formal o fallback documentado con SHA verificado),
   `scrum` actualiza `.team/BACKLOG.md` a `Hecho`, commitea, hace push a la
   misma rama y pide a `reviewer` una confirmación final del nuevo head (solo
   cambia el backlog). Con esa aprobación final y checks verdes, `scrum` fusiona
   el PR en GitHub/GitLab. Nunca fusiona sin aprobación, ni con checks
   pendientes/rojos. Con `cuenta-distinta` un rechazo de autoaprobación deja la
   tarea `Bloqueado`.
7b. **Despliegue y operación (opcional, según `project.md`):** si el proyecto
   indica despliegue y el requerimiento lo afecta, `scrum` lanza a `devops` tras
   el merge para verificar despliegue/salud/monitoreo y, si hay incidente,
   ejecutar el plan de rollback/hotfix del perfil con los permisos que el
   proyecto le haya ampliado; si no puede ejecutar, `devops` reporta bloqueo y
   `scrum` registra el incidente. `scrum` nunca ejecuta comandos de operación ni
   rollback por su cuenta.
8. **Cierre:** `scrum` vuelve al checkout principal, sincroniza la rama base,
   elimina el worktree y la rama, y entrega al PM un resumen final (REQ/T, PR,
   commits, pruebas, veredicto del revisor, merge y limpieza).
9. **Bloqueo (única excepción):** si falla una herramienta (worktree, GitHub,
   entorno de verificación), hay riesgo irreversible/seguridad/credenciales, la
   configuración del proyecto está incompleta o se agotan los 3 ciclos, `scrum`
   marca la tarea como `Bloqueado` en `.team/BACKLOG.md` y reporta el motivo
   exacto sin inventar ni continuar a ciegas.

Los comandos `/tarea`, `/revision` y `/revision-pr` quedan como herramientas
internas o de recuperación manual; el PM no necesita usarlos en el flujo normal.

## Convenciones

- Artefactos: `.team/requirements/REQ-NNN-<slug>.md`, `.team/adr/NNNN-<slug>.md`,
  `.team/qa/T-NNN-qa.md` (informe final de QA archivado por `scrum`),
  `.team/BACKLOG.md`.
- Estados del backlog: `Pendiente`, `En curso` (implementación/QA o corrección
  tras rechazo), `En revisión` (PR abierto o actualizado, en revisión),
  `Hecho` (se marca en el commit de cierre tras la aprobación válida y se
  confirma con `reviewer` sobre el head final antes del merge; si la
  confirmación falla, vuelve a `En curso`), `Bloqueado`,
  `Descartado`.
- Nombres de worktree: `req-NNN-<slug>`; rama de tarea: `task/T-NNN`.
- **Método de merge:** por defecto merge commit, para que la limpieza con
  `git branch -d task/T-NNN` funcione. Si `.team/project.md` declara
  squash/rebase, `scrum` debe tener permitido `git branch -D task/*` tras
  verificar que el PR se fusionó.
- Commits en español con conventional commits.
- **Push y merge:** solo `scrum` puede hacer push de ramas `task/*` y fusionar
  un PR tras una aprobación válida según `.team/project.md`: `APPROVE` formal o
  `misma-cuenta-fallback` (comentario de review evento `COMMENT` o comentario
  del PR con `VEREDICTO: APPROVE (misma-cuenta-fallback)` y
  `HEAD: <sha-completo>`).
  Prohibido push directo a la rama base y force-push; `dev`, `qa`, `reviewer` y
  los especialistas nunca hacen push ni merge.
- Máximo de subagentes/trabajos activos en paralelo: el indicado en
  `.team/project.md` (por defecto 4 subagentes; `scrum` coordina y no cuenta
  como subagente).
- **Verificación siempre con el comando de `.team/project.md`**, ejecutado en el
  worktree y en el entorno que indique el perfil (Docker, local u otro).
- **Guía de diseño/UX siempre:** la declarada en `.team/project.md`. Si el
  proyecto usa un design system, los roles deben respetarlo en su ámbito; si no
  aplica, `ux` no interviene salvo que el requerimiento toque UI.
- **Gate de PR:** solo `reviewer` aprueba o rechaza PRs, y solo con checks
  verdes, sin P1/P2 y con la conformidad del proyecto verificada. `scrum` nunca
  publica reviews, comentarios de veredicto ni marcadores `VEREDICTO:`/`HEAD:`.
  El merge lo ejecuta `scrum` después de una aprobación válida según
  `.team/project.md`: `APPROVE` formal de una identidad revisora distinta o, si
  la política es `misma-cuenta-fallback`, comentario de review (evento
  `COMMENT`) o comentario del PR con `VEREDICTO: APPROVE
  (misma-cuenta-fallback)` y `HEAD: <sha-completo>`, sin branch protection que
  exija review formal aprobada. Los rechazos con una sola cuenta usan
  `VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` y `HEAD: <sha-completo>`.
- Tareas fuera de git (administración del servidor, otros repos, etc.) no usan
  este flujo.

## Correspondencia con el proceso BPMN

El proceso de referencia del equipo está en `docs/bpmn/` (BPMN 2.0, SVG y PNG
del flujo «Equipo de Desarrollo IT»). Su correspondencia con este equipo es:

| Carril / pool BPMN | Responsabilidad | Rol(es) en OpenCode |
|---|---|---|
| Negocio / Cliente | Solicita la iniciativa y recibe la entrega | PM / Product Owner (humano) |
| Producto (PO / Analista) | Refina historia y criterios; prioriza; valida el resultado | `scrum` + `analyst` + `ux` |
| Desarrollo | Análisis técnico, viabilidad, diseño, implementación, PR y revisión | `architect` + `dev` + `reviewer` |
| Calidad (QA) | Pruebas funcionales, regresión y aceptación; registro de defectos | `qa` |
| DevOps / SRE | Despliegue, verificación de salud, monitoreo, rollback/hotfix | `devops` (opcional según el perfil) |

Los puntos de decisión del BPMN se cubren así: «¿Priorizada?» y «¿Viable?» los
resuelve `scrum` con los informes de `analyst`/`architect` y los registra en el
REQ; «¿Revisión y CI OK?» corresponde a `qa` + `reviewer`; «¿Aceptado?» a `qa`
con los criterios del REQ; «¿Incidente?» a `devops` con el plan de rollback del
perfil.

## Límites conocidos

- Incluye `devops` (DevOps/SRE) de forma opcional; no hay roles dedicados de
  Datos/IA todavía; se añaden si el uso lo pide.
- `scrum` depende de las utilidades de worktree/sesión de OpenCode y de acceso
  GitHub/GitLab (MCP `default_github` o `gh`/`glab` según `project.md`);
  `reviewer` requiere acceso de lectura/review al proveedor. Si faltan, el ciclo
  queda `Bloqueado`.
- `reviewer` no puede aprobar si no puede verificar el head exacto del PR.
- **Aprobación con una sola cuenta Git:** proveedores como GitHub rechazan el
  `APPROVE` formal si la credencial es autora del PR (`Can not approve your own
  pull request`) y también el `REQUEST_CHANGES` formal. Recomendado: `reviewer`
  usa una cuenta/token distinto (`cuenta-distinta`). Alternativa declarada en
  `.team/project.md`: `misma-cuenta-fallback`, con review en modo comentario
  (evento `COMMENT`) o comentario del PR que incluye
  `VEREDICTO: APPROVE (misma-cuenta-fallback)` o
  `VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` y
  `HEAD: <sha-completo>`, sin branch protection que exija review formal
  aprobada. `scrum` no publica marcadores: busca ambos en reviews y comentarios,
  valida el SHA y los checks antes de fusionar; es un control de proceso, no una
  separación técnica de identidades. Si la política no lo permite, la tarea
  queda `Bloqueado`.
- Los worktrees nacen en HEAD detached: `scrum` crea la rama `task/<ID>`.
- Si el proyecto verifica en contenedores, el perfil debe indicar cómo montar el
  worktree (el contenedor de desarrollo, si existe, puede montar solo el
  checkout principal).
