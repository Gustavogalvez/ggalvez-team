# Equipo OpenCode base y agnóstico

Equipo autónomo de agentes para OpenCode reutilizable en cualquier proyecto: el
PM escribe un requerimiento y el equipo completa análisis, implementación, QA,
PR/MR, revisión, merge y cierre. No asume stack, diseño ni verificador; GitHub
es el proveedor por defecto y todo lo específico se declara en
`.team/project.md` (la inicialización adapta también GitLab u otro proveedor).

![Proceso BPMN de referencia — Equipo de Desarrollo IT](docs/bpmn/equipo-desarrollo-it.png)

## Contenido

| Ruta | Qué es |
|---|---|
| `.opencode/agents/` | Roles: `scrum`, `analyst`, `architect`, `ux`, `dev`, `qa`, `reviewer`, `devops` |
| `.opencode/commands/` | `/requerimiento`, `/tarea`, `/revision`, `/revision-pr` |
| `.team/` | Flujo (`.team/README.md`), perfil del proyecto (`project.md`), backlog y plantillas |
| `prompts/` | Prompts para instalar el equipo e inicializarlo con preguntas |
| `docs/bpmn/` | Proceso BPMN 2.0 de referencia (`.bpmn`, `.svg`, `.png`, generador Go) |
| `docs/AGENTS-team-snippet.md` | Bloque listo para añadir a `AGENTS.md` |
| `scripts/init-team.sh` | Instalador en un proyecto destino (no sobrescribe sin `--force`) |
| `tools/validate/`, `tests/` | Validador Go del repo y pruebas del instalador, validador y BPMN |
| `CONTRIBUTING.md`, `SECURITY.md`, `LICENSE` | Guía de contribución, reporte de seguridad y licencia MIT |

## Instalación

### Con un prompt de agente (recomendado)

Entrega a tu agente OpenCode el contenido de `prompts/instalar-equipo.md` (o
pídele que lo lea de este repo) dentro del proyecto destino. El agente copia
`.opencode/`, `.team/`, `prompts/`, `docs/bpmn/` y
`docs/AGENTS-team-snippet.md`, integra el snippet en `AGENTS.md` y no
sobrescribe nada sin confirmación.

Después, pídele que ejecute `prompts/inicializar-equipo.md`: hace preguntas
sobre el proyecto (tipo, stack, diseño/UX, verificación, Git, integraciones,
despliegue y roles) y adapta `.team/project.md`, `AGENTS.md` y los roles de
`.opencode/agents/*.md` a las respuestas.

### Con el script

```bash
scripts/init-team.sh /ruta/al/proyecto          # no sobrescribe archivos existentes
scripts/init-team.sh /ruta/al/proyecto --force  # reemplaza archivos del equipo
```

Después ejecuta `prompts/inicializar-equipo.md` (o completa `.team/project.md`
a mano si no usas el prompt de inicialización). El script también integra
`docs/AGENTS-team-snippet.md` en `AGENTS.md`: lo crea si no existe o añade la
sección al final si falta, sin duplicarla ni sobrescribir el contenido previo.
Los archivos sobrescritos con `--force` y el `AGENTS.md` previo a un append se
guardan en `.team-install-backup/<marca>/`; añade `.team-install-backup/` a tu
`.gitignore` o bórralo cuando hayas verificado la instalación.

## Requisitos

- OpenCode con subagentes, worktrees y `session.move`.
- Repo Git con remoto `origin` y acceso de lectura/escritura al proveedor Git
  (MCP de GitHub, `gh`, `glab` u otro según `project.md`).
- Comando de verificación del proyecto ejecutable por `dev` y `qa` en el
  worktree.

## Integración con `AGENTS.md`

Tras instalar, `docs/AGENTS-team-snippet.md` contiene el bloque que debe ir en
el `AGENTS.md` del proyecto apuntando a `.team/README.md` y `.team/project.md`.
El prompt `prompts/instalar-equipo.md` y el script `scripts/init-team.sh`
integran el snippet automáticamente (crean `AGENTS.md` si no existe o añaden la
sección sin pisar el contenido previo), y `prompts/inicializar-equipo.md` lo
actualiza con las decisiones del proyecto.

## Roles

| Rol | Agente | Escritura | Cuándo |
|---|---|---|---|
| Scrum / PM autónomo | `scrum` | `.team/` y rama/worktree vía Git | Orquesta el ciclo completo |
| Business Analyst | `analyst` | no | Reglas y criterios verificables |
| Tech Lead | `architect` | no | Enfoque técnico, riesgos y ADR |
| UX/UI | `ux` | no | Superficie visible; guía de diseño de `project.md` |
| Desarrollo | `dev` | sí (worktree) | Implementa y verifica la tarea |
| QA | `qa` | no | Revisa diff, ejecuta verificaciones y reporta |
| Revisor de PR/MR | `reviewer` | no (solo voto en Git) | Valida el PR/MR abierto y aprueba o pide cambios |
| DevOps/SRE | `devops` | no | Opcional: despliegue, salud, monitoreo y rollback |

## Flujo resumido

1. El PM escribe `/requerimiento <texto>` (único paso humano).
2. `scrum` lanza análisis en paralelo y prepara worktree `req-NNN-<slug>` y rama `task/T-NNN`.
3. `dev` implementa y verifica; `qa` revisa; si hay P1/P2, se repite (máx. 3 ciclos).
4. `scrum` commitea el estado `En revisión` en `.team/`, hace push de la rama y abre el PR/MR.
5. `reviewer` valida el head exacto y deja `APPROVE`/`REQUEST_CHANGES` formal o, solo si `project.md` lo permite con `misma-cuenta-fallback`, review en modo comentario (evento `COMMENT`) o comentario del PR con `VEREDICTO: APPROVE (misma-cuenta-fallback)` o `VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` + `HEAD: <sha-completo>` (máx. 3 rondas). Si pide cambios, se corrige y se hace push a la misma rama, sin abrir otro PR.
6. Tras aprobación válida, `scrum` pasa el backlog a `Hecho`, pide confirmación final del nuevo head a `reviewer` y, con checks verdes, fusiona, sincroniza, limpia y reporta.
7. Si falla una herramienta, falta configuración o se agotan los ciclos, la tarea queda `Bloqueado` y se reporta el motivo.

Detalle completo en `.team/README.md`; correspondencia con el BPMN en la sección
«Correspondencia con el proceso BPMN» del mismo archivo.

## Personalización

- `.team/project.md` es la fuente de verdad del proyecto: stack, guía de
  diseño/UX, comandos de verificación, Git, integraciones, despliegue y roles.
- `prompts/inicializar-equipo.md` guía la entrevista inicial y modifica los
  roles, permisos e integraciones según el proyecto (GitHub/GitLab, Jira,
  Trello, correo, etc.). Nunca pide secretos ni credenciales.
- Si el proyecto no tiene UI o despliegue, el prompt desactiva o retira `ux` y
  `devops` de forma coherente en agentes, README y `AGENTS.md`.

## Límites conocidos

- Incluye `devops` opcional; no hay roles dedicados de Datos/IA todavía.
- `scrum` y `reviewer` dependen de acceso a Git (MCP de GitHub, `gh`, `glab` u
  otro según el perfil) y de las utilidades de worktree/sesión de OpenCode.
- **Aprobación con una sola cuenta Git:** GitHub rechaza el `APPROVE` formal si
  la credencial es autora del PR (`Can not approve your own pull request`) y
  también el `REQUEST_CHANGES` formal. Por defecto (`cuenta-distinta`)
  `reviewer` debe usar una cuenta/token distinto al que crea/pushea PRs. Si solo
  hay una cuenta, `.team/project.md` puede declarar `misma-cuenta-fallback`:
  `reviewer` publica una review en modo comentario (evento `COMMENT`) o un
  comentario del PR con `VEREDICTO: APPROVE (misma-cuenta-fallback)` o
  `VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` y
  `HEAD: <sha-completo>`, sin branch protection que exija review formal
  aprobada. `scrum` no publica marcadores: los busca en reviews y comentarios,
  valida el SHA y los checks antes de fusionar. Es un control de proceso, no una
  separación técnica de identidades; se recomienda `cuenta-distinta`. Si la
  política no lo permite, la tarea queda `Bloqueado`.
- **Proveedor por defecto:** el equipo base usa GitHub (`gh pr`, MCP
  `default_github`); `prompts/inicializar-equipo.md` adapta permisos, comandos
  y README a GitLab u otro proveedor.
- **Límites de permisos:** `edit` no bloquea escrituras hechas por shell y los
  denies de shell son patrones de comando; las reglas de texto de cada rol son
  obligatorias. `qa` y `reviewer` usan `shell "*" deny` con allowlist de
  lectura: añade el comando de check del proyecto en sus permisos al
  inicializar. Las herramientas MCP de escritura están denegadas salvo las
  mínimas de `reviewer` (review/comentario) y `scrum` (crear/fusionar PR). Para
  que `devops` ejecute health checks o rollback, amplía sus permisos de forma
  acotada y declara los comandos en `.team/project.md`.

## Validación del repo base

Requisitos de desarrollo: Go 1.24+, Bash, Perl (usado por las pruebas de
regresión) y Git.

```bash
go mod download
go run ./tools/validate         # estructura, YAML, enlaces, BPMN, privacidad e historial
bash tests/test-install.sh      # matriz del instalador y AGENTS.md
bash tests/test-validate.sh     # regresiones del validador
bash tests/test-bpmn.sh         # generador Go = BPMN/SVG versionados
```

La CI (`.github/workflows/ci.yml`) ejecuta `go vet ./...`, la validación y las
tres suites de pruebas en cada push y pull request. Lee `CONTRIBUTING.md` antes
de proponer cambios y usa `SECURITY.md` para reportar vulnerabilidades. Licencia:
MIT (`LICENSE`).

## Enlaces

- Flujo y convenciones: `.team/README.md`
- Perfil del proyecto: `.team/project.md`
- Proceso BPMN: `docs/bpmn/README.md`
- Contribución: `CONTRIBUTING.md`
- Seguridad: `SECURITY.md`
