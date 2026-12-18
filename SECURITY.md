# Seguridad

Este repositorio contiene configuración de agentes, prompts, plantillas y
scripts de instalación; no almacena credenciales ni secretos.

## Reportar una vulnerabilidad

No abras un issue público con detalles explotables ni incluyas tokens,
contraseñas o datos personales. Usa la pestaña **Security → Report a
vulnerability** del repositorio en GitHub para enviar un informe privado.

Incluye, si es posible: archivo y línea afectados, impacto, pasos de
reproducción y una propuesta de corrección.

## Alcance

- Permisos de los agentes (`.opencode/agents/*.md`) y comandos que puedan
  ejecutar acciones destructivas, push o merge no autorizados. En la base,
  `analyst`, `architect`, `ux`, `devops`, `dev` y `qa` deniegan todas las
  herramientas MCP de escritura; `reviewer` solo conserva permitidas las de
  review/comentario y `scrum` las de crear/fusionar PR. `qa` y `reviewer` usan
  `shell "*" deny` con allowlist de lectura.
- `scripts/init-team.sh`: sobrescritura de archivos, manejo de rutas, symlinks,
  preflight de origen y backups en `.team-install-backup/` (sobrescrituras con
  `--force` y `AGENTS.md` antes de añadir la sección). Añade ese directorio a
  `.gitignore` o bórralo tras verificar la instalación.
- `prompts/*.md`: instrucciones que puedan pedir o filtrar secretos, o
  sobrescribir archivos sin confirmación.
- Dependencias de desarrollo declaradas en `go.mod`/`go.sum` y el workflow de
  CI.

## Limitaciones de seguridad conocidas

- Los permisos de shell son patrones de comandos y las herramientas MCP se
  niegan por lista explícita; no constituyen un sandbox aislado. Las reglas de
  conducta de cada rol y la revisión del diff siguen siendo obligatorias.
- En `misma-cuenta-fallback` la misma credencial crea el PR y publica el
  veredicto en un comentario: es un control de proceso, no una separación
  técnica. Para separación real usa `cuenta-distinta` (cuenta o token distinto
  para `reviewer`).
- El validador revisa el árbol de trabajo (incluidos SVG y metadatos PNG),
  enlaces, YAML, BPMN y el historial Git accesible para patrones de privacidad;
  no sustituye una auditoría de seguridad humana ni revisa commits inalcanzables
  que ya no estén en la historia de la rama.

## Buenas prácticas al adoptar el equipo

- No escribas tokens ni contraseñas en `.team/project.md`; usa variables de
  entorno o el gestor de secretos del entorno de ejecución.
- Revisa la política de aprobación en `.team/project.md`: con una sola cuenta
  Git, `misma-cuenta-fallback` requiere que la branch protection no exija una
  review formal aprobada.
- Amplía los permisos de `devops` solo para los comandos de salud, despliegue o
  rollback que autoricen explícitamente en `.team/project.md`.
