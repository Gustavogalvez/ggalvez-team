# Prompt — Instalar el equipo base en un proyecto

Actúa como instalador del equipo OpenCode base y agnóstico descrito en este
repositorio. No escribas código de aplicación ni inventes configuración del
proyecto.

## Datos necesarios

- **Repositorio base del equipo:** `RUTA_O_URL_DEL_REPO` (si no se ha indicado
  y no estás dentro de él, pregúntamelo antes de continuar).
- **Proyecto destino:** el directorio actual del proyecto, salvo que se indique
  otra ruta.

## Pasos

1. Obtén una copia verificada del repositorio base:
   - Si es una URL, clónala en un directorio temporal
     (`tmp="$(mktemp -d)"` y `git clone <URL> "$tmp"`). Fija una rama/tag/commit
     conocido si el usuario lo indica (`git -C "$tmp" checkout --detach <ref>`),
     muestra el remoto y `git -C "$tmp" rev-parse HEAD`, y pide confirmación
     explícita antes de ejecutar cualquier script de esa copia.
   - Si es una ruta local, úsala directamente sin modificarla.
   - Si no tienes acceso ni a la ruta ni a la URL, detente, pide acceso al
     repositorio base y no instales nada.
2. Comprueba si en el destino ya existen `.opencode/`, `.team/`, `docs/bpmn/`,
   `docs/AGENTS-team-snippet.md` o `prompts/`. Si existen archivos que se van a
   reemplazar, muéstralos y pide confirmación explícita antes de sobrescribir.
   Si no puedes preguntar, detente sin modificar nada.
3. Instala el equipo ejecutando `scripts/init-team.sh <ruta-destino>` desde la
   copia del repositorio base, sin `--force` salvo autorización explícita (con
   `--force` el script respalda en `.team-install-backup/` los archivos
   sobrescritos; también respalda `AGENTS.md` antes de añadirle la sección). Si
   el script no se puede ejecutar, copia manualmente `.opencode/`, `.team/`,
   `prompts/`, `docs/bpmn/` y `docs/AGENTS-team-snippet.md` desde esa misma
   copia ya disponible, preservando los archivos existentes.
4. Verifica que quedaron instalados los agentes, comandos, `.team/project.md`,
   `.team/README.md`, plantillas, `prompts/`, `docs/bpmn/` y
   `docs/AGENTS-team-snippet.md`.
5. Integra `docs/AGENTS-team-snippet.md` en el `AGENTS.md` del proyecto:
   - Si no existe `AGENTS.md`, créalo con el encabezado `# AGENTS.md` seguido de
     una línea en blanco y el contenido del snippet (igual que el instalador).
   - Si existe y no contiene la sección `Flujo de equipo (autónomo)`, añádela al
     final sin borrar ni reescribir el contenido existente.
   - Si ya la contiene, no la dupliques.
   - Si existe `.team-install-backup/`, añádelo a `.gitignore` o indícalo al PM
     para eliminarlo tras verificar la instalación.
6. Limpia el directorio temporal si lo usaste.
7. No hagas commit ni push salvo que el usuario lo pida. Muestra `git status` y
   la lista de archivos nuevos o modificados.
8. Termina indicando este siguiente paso: ejecutar
   `prompts/inicializar-equipo.md` para entrevistar al equipo y adaptar
   `.team/project.md`, los roles y los comandos al proyecto.

## Restricciones

- No sobrescribas archivos existentes sin confirmación.
- No pidas ni guardes contraseñas, tokens, claves API ni credenciales.
- No modifiques código de aplicación ni instales dependencias.
- No instales nada si falta acceso al repositorio base.
