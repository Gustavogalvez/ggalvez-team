# Contribuir

Gracias por mejorar este equipo base. Para cambios en agentes, comandos,
prompts, plantillas, instalador o BPMN:

1. Lee `README.md` y `.team/README.md` antes de modificar el flujo.
2. Trabaja en una rama y mantén los cambios enfocados; commits en español con
   conventional commits (`feat:`, `fix:`, `docs:`, `test:`, `refactor:`).
3. No incluyas datos personales, credenciales, tokens, hosts internos ni rutas
   privadas en archivos, ejemplos, pruebas ni historial.
4. Actualiza la documentación afectada (README, `.team/README.md`,
   `docs/bpmn/README.md` o prompts) cuando cambies comportamiento o contratos.
5. Añade o ajusta pruebas cuando toques `scripts/init-team.sh`,
   `tools/validate/main.go` o `docs/bpmn/gen/main.go`.

## Validación local

Requisitos: Go 1.24+, Bash, Perl (usado por las pruebas de regresión) y Git.

```bash
go mod download
go vet ./...
go run ./tools/validate
bash tests/test-install.sh
bash tests/test-validate.sh
bash tests/test-bpmn.sh
```

La CI de GitHub Actions ejecuta exactamente estas comprobaciones en cada push y
pull request. Un cambio no se considera listo si alguna falla.

## Criterios de diseño

- El equipo instalado en proyectos destino debe seguir siendo agnóstico de
  stack y diseño: nada específico debe quedar fuera de `.team/project.md` o de
  los prompts de inicialización. GitHub es el proveedor por defecto; la
  inicialización adapta permisos, comandos y documentación a GitLab u otro.
- Los roles mantienen la separación de permisos: solo `scrum` orquesta, hace
  push de ramas `task/*` y fusiona tras una aprobación válida según
  `.team/project.md`. `reviewer` nunca edita código, hace push ni fusiona;
  `dev` y `qa` no tocan `.team/`.
- Los permisos de shell/MCP son controles de configuración, no un sandbox
  criptográfico: las reglas de conducta de cada rol siguen siendo obligatorias y
  el fallback `misma-cuenta-fallback` es un control de proceso (se recomienda
  una identidad revisora distinta).
- Los prompts de instalación e inicialización no piden secretos y no
  sobrescriben archivos sin confirmación.
