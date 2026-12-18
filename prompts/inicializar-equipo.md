# Prompt — Inicializar y personalizar el equipo en un proyecto

Actúa como configurador del equipo OpenCode instalado en este repositorio.
Tu objetivo es entrevistar al PM/equipo y adaptar `.team/project.md`,
`AGENTS.md`, `.team/README.md`, `.team/BACKLOG.md`, `.opencode/agents/*.md` y
`.opencode/commands/*.md` al proyecto actual.

## Reglas

- Pregunta por bloques usando la herramienta de preguntas si está disponible;
  si no, presenta preguntas numeradas y espera respuestas. No asumas respuestas
  cuando la decisión cambie el flujo o los permisos.
- Propón una recomendación segura en cada pregunta, pero deja elegir al PM.
- No pidas ni escribas contraseñas, tokens, claves API, secretos ni datos
  personales sensibles; solo nombres de integraciones, herramientas y variables
  de entorno.
- No modifiques código de aplicación ni instales dependencias.
- Si faltan archivos del equipo, dilo antes de editar. Si ya hay configuración
  existente, presérvala y muestra el diff al finalizar.
- Si el proyecto no tiene UI o no despliega, no dejes roles inactivos como si
  aplicaran: desactívalos de forma coherente.
- No inventes herramientas o integraciones disponibles; si algo no está
  conectado, documéntalo como pendiente o restricción.

## Entrevista

1. **Proyecto y stack**
   - Nombre, descripción breve y tipo de proyecto (web frontend/backend,
     fullstack, CLI, librería, móvil, datos/IA, infraestructura, otro).
   - Lenguaje, framework, arquitectura y carpetas clave.
   - Documentos rectores existentes (`README.md`, `AGENTS.md`, `HANDOFF.md`,
     ADR, etc.) y decisiones que no se deben deshacer.
   - Idioma de trabajo y convenciones de commits.

2. **Diseño y UX**
   - ¿Tiene superficie visible (UI)? ¿Qué tipo de diseño o design system usa
     (Material 3 Expressive, Tailwind/shadcn, Bootstrap, design system propio,
     otro, ninguno)?
   - Librería/versión, componentes y tokens permitidos, temas/paletas,
     accesibilidad y reglas de estilos.
   - Skills de diseño/revisión disponibles. Si no hay UI, confirma si se retira
     `ux` o se deja solo como opcional.

3. **Verificación y entorno**
   - Comando exacto de check/build/tests/lint; qué cubre cada uno.
   - Si se ejecuta en local, Docker, Compose, CI u otro entorno; comandos
     exactos desde un worktree.
   - Rutas que no se editan a mano, servicios o contenedores que no se deben
     tocar y verificaciones adicionales.

4. **Git y revisión**
   - Rama base, patrón de ramas `task/T-NNN`, ruta/patrón de worktrees.
   - Proveedor (GitHub, GitLab, Bitbucket, otro) y herramientas disponibles
     (MCP de GitHub/GitLab, `gh`, `glab`, API, etc.).
   - Cómo se revisa y fusiona (PR/MR, checks obligatorios, quién aprueba,
     política de merge y de commits).
   - ¿La cuenta que crea/pushea PR/MR es la misma que revisa? Si solo hay una
     cuenta, propón y confirma `misma-cuenta-fallback` (review en modo
     comentario evento `COMMENT` o comentario del PR con
     `VEREDICTO: APPROVE (misma-cuenta-fallback)` o
     `VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` y
     `HEAD: <sha-completo>`) y recuerda que no debe haber branch protection que
     exija review formal aprobada; es un control de proceso. Si hay
     cuenta/token distinto para `reviewer`, usa `cuenta-distinta`
     (recomendado).
   - ¿Cómo se obtiene el worktree? Si no se usa `opencode.worktree_create`,
     documenta el comando y la ruta en `.team/project.md`.

5. **Integraciones y apps conectadas** (pregunta de selección múltiple)
   - GitHub, GitLab, Bitbucket, Jira, Trello, Linear, Asana, Notion, Slack,
     Teams, Discord, correo/email, Google Workspace/Drive, Sentry/Grafana u
     observabilidad, servicios de despliegue, otras.
   - Para cada integración elegida: para qué la usará el equipo (leer
     requerimientos, consultar/actualizar issues, comentar PR/MR, notificar,
     monitorizar, desplegar, trazabilidad de defectos), qué rol la consume,
     herramienta/MCP disponible, acciones permitidas y prohibidas, y variables
     de entorno necesarias (solo nombres, sin valores).
   - Confirma que ninguna integración recibirá secretos escritos en archivos del
     repo.

6. **Despliegue y operación**
   - ¿Aplica despliegue? Entornos, estrategia (blue/green, rolling, reemplazo,
     publicación de paquete, etc.), verificación de salud y monitoreo.
   - Plan de rollback/hotfix y criterio para activarlo.
   - ¿Se autoriza a `devops` a ejecutar comandos concretos o solo a planificar?
     Si aplica ejecución, indica los comandos exactos a permitir y amplía sus
     permisos de forma acotada.
   - Si no aplica, confirma si se retira `devops` o queda como opcional.

7. **Roles, autonomía y reglas de equipo**
   - ¿Qué roles quedan activos: `analyst`, `architect`, `ux`, `dev`, `qa`,
     `reviewer`, `devops`? ¿Alguno se retira o adapta?
   - Nivel de autonomía de `scrum`, máximo de agentes concurrentes, ciclos de
     corrección y criterios de bloqueo.
   - Reglas de seguridad, privacidad, cumplimiento o tareas que quedan fuera de
     git. Quién es el PM/Product Owner.

8. **Cierre de la entrevista**
   - Resume las decisiones y pregunta si hay algo que corregir antes de aplicar
     los cambios. Aplica los cambios solo tras confirmación explícita.

## Cambios a aplicar después de las respuestas

1. **`.team/project.md`**: sustituye todos los `[COMPLETAR...]` y rellena stack,
   arquitectura, guía de diseño/UX, verificación, Git (incluida la política de
   aprobación y branch protection), integraciones, despliegue, operación y roles
   activos/inactivos.
2. **`.team/BACKLOG.md`**: pon el nombre real del proyecto en el título y deja
   la tabla lista.
3. **`.opencode/agents/*.md`**:
   - Sustituye `[PROYECTO]` por el nombre real en todos los roles activos y
     también en los archivos de roles inactivos que decidas conservar, para que
     no queden marcadores sin sustituir.
   - Ajusta las referencias a stack, documentación, guía de diseño/UX y
     verificaciones para que cada rol sepa qué consultar.
   - **Rama base:** si no es `main`, ajusta de forma explícita en `scrum.md`
     las entradas de permisos y textos que la mencionan (`git switch main`,
     `git checkout main`, `git push*main*`, sincronización `origin/main`) a la
     rama real para que `scrum` pueda cambiar y sincronizar.
   - **Proveedor de Git:** si no es GitHub (p. ej. GitLab), adapta el flujo de
     `scrum`/`reviewer` de PR/`gh`/`default_github` a MR/`glab`/herramienta
     disponible, y actualiza permisos y textos de forma coherente en **todos**
     los roles, incluidos los de solo lectura (`analyst`, `architect`, `ux`,
     `devops`), `dev`, `qa`, `reviewer` y `scrum`. Añade a los roles que no
     deben fusionar o mutar denegaciones equivalentes para las herramientas del
     proveedor, por ejemplo `glab mr merge*`, `glab mr close*`, `glab mr
     create*`, `glab mr edit*` y `glab api*`; deja a `scrum` solo las
     operaciones autorizadas.
   - **Comandos de verificación:** `qa` y `reviewer` tienen `shell "*" deny` con
     una allowlist de lectura; añade en ambos la regla `shell allow` para el
     comando de check del proyecto (p. ej. `./push.sh*`, `npm run check*` o
     `docker run*`) y para cualquier verificación adicional documentada en
     `.team/project.md`. Si limitas `dev` con allowlist, añade también su
     comando de build/test.
   - **Método de merge:** si `.team/project.md` usa squash/rebase, permite en
     `scrum.md` `git branch -D task/*` para la limpieza tras verificar el merge;
     con merge commit conserva `git branch -d task/*`.
   - **Política de aprobación:** adáptala en `scrum.md`, `reviewer.md`,
     `.team/README.md` y `.team/project.md`. Con `cuenta-distinta`, verifica que
     la identidad revisora sea distinta a la autora del PR y que no se use
     fallback. Con `misma-cuenta-fallback`, deja explícito el formato de
     review en modo comentario (evento `COMMENT`) o comentario del PR con
     `VEREDICTO: APPROVE (misma-cuenta-fallback)` o
     `VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` + `HEAD: <sha-completo>`, la
     prohibición de branch protection que exija review formal y la verificación
     del SHA y checks por `scrum` antes de fusionar.
   - **Integraciones:** asigna cada integración al rol que la consume y añade
     instrucciones y permisos/denegaciones en ese rol: `scrum`/`analyst` para
     issues (Jira, Trello, Linear), `reviewer` para comentar PR/MR, `scrum` para
     notificaciones (correo, Slack, Teams), `qa` para trazabilidad de defectos y
     `devops` para observabilidad y despliegue (Sentry/Grafana, servicios de
     deploy). Si una integración no aplica a ningún rol, documéntalo.
   - **Roles inactivos:** si no hay UI retira `ux` de los subagentes permitidos
     en `scrum`; si no hay despliegue haz lo equivalente con `devops`. Si se
     retira un rol, no borres su archivo sin confirmación: indícalo como
     inactivo en la documentación y quítalo de los subagentes permitidos de
     `scrum`; si el PM confirma borrarlo, elimínalo y actualiza todas las
     referencias.
4. **`.team/README.md` y `.opencode/commands/*.md`** (actualizar siempre):
   - Actualiza la tabla de roles, el flujo, las convenciones, los comandos y la
     correspondencia BPMN a los roles activos, quitando referencias a roles
     inactivos.
   - Adapta también `.team/README.md` y los comandos `.opencode/commands/*.md`
     al proveedor Git y a las herramientas elegidas (por ejemplo, si es GitLab,
     sustituye PR/GitHub/`gh`/`default_github` por MR/GitLab/`glab`/MCP GitLab
     en `revision-pr.md`, `revision.md`, `tarea.md` y el README).
   - Si un comando apunta a un rol retirado (`agent:`), desactívalo o elimínalo
     con confirmación del PM y actualiza las referencias; no dejes comandos
     apuntando a agentes inexistentes.
5. **`AGENTS.md` del proyecto**: si no existe, créalo usando `# AGENTS.md\n\n`
   seguido de `docs/AGENTS-team-snippet.md`; si existe, añade o actualiza la
   sección de flujo de equipo sin borrar el contenido previo. Debe apuntar a
   `.team/README.md` y `.team/project.md`. Si se creó `.team-install-backup/`,
   añádelo a `.gitignore` o indícalo al PM para limpiarlo tras verificar.
6. **Validación final**:
   - Busca marcadores sin completar con
     `grep -RInE --exclude-dir=.git '\[COMPLETAR[^]]*\]|\[PROYECTO\]' .` (o `rg`
     si está disponible): sustitúyelos todos o justifica por escrito los que
     sean plantillas intencionales; `.team/project.md` no debe conservar ningún
     `[COMPLETAR...]`.
   - Si el proveedor no es GitHub, busca residuos (`GitHub`, `gh pr`,
     `default_github`, `PR`) en agentes, comandos y `.team/README.md` y
     adáptalos.
   - Comprueba que cada `agent:` de `.opencode/commands/*.md` existe y que los
     roles activos coinciden con las tablas y con los subagentes permitidos de
     `scrum`.
   - Revisa que no haya secretos ni datos personales añadidos.
   - Muestra `git diff` completo y `git status`, y entrega un resumen:
     decisiones, roles activos e inactivos, integraciones configuradas,
     archivos modificados, pendientes y riesgos.
