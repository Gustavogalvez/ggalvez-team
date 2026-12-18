---
description: Revisión de un PR en GitHub; valida, aprueba o solicita cambios (interno o recuperación)
agent: reviewer
subagent: true
---

Revisa el pull request indicado siguiendo `.opencode/agents/reviewer.md`,
`.team/README.md` y `.team/project.md`:

$ARGUMENTS

Usa las herramientas de GitHub disponibles para leer el PR y dejar el veredicto
según la política de aprobación de `.team/project.md` (`APPROVE` o
`REQUEST_CHANGES` formal con identidad revisora distinta, o
`misma-cuenta-fallback` con review en modo comentario (evento `COMMENT`, no
`APPROVE`) o comentario del PR con
`VEREDICTO: APPROVE (misma-cuenta-fallback)` o
`VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)` y
`HEAD: <sha-completo>`).
No edites código, no hagas push ni merge. Termina con el resumen para el PM.
