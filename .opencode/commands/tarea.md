---
description: Ejecuta una tarea del backlog en el worktree actual (interno o recuperación)
agent: dev
---

Ejecuta la tarea $ARGUMENTS del backlog. Lee `.team/project.md`, `.team/BACKLOG.md`, su
requisito en `.team/requirements/` y los ADR aplicables, y sigue `AGENTS.md` y
`.opencode/agents/dev.md`.

Trabaja solo en este worktree y su rama, ejecuta el comando de verificación de
`.team/project.md`, deja los cambios en un commit de la rama de la tarea y no
hagas push ni edites `.team/`. Termina con el resumen de rama, commit, archivos
y pruebas.
