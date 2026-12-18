# Diagrama BPMN — Equipo de Desarrollo IT

Proceso BPMN 2.0 de **desarrollo y entrega de software**: desde la solicitud del negocio hasta la validación de la entrega en producción, incluyendo retrabajo, QA/UAT y gestión de incidentes.

## Archivos

| Archivo | Uso |
|---|---|
| `equipo-desarrollo-it.bpmn` | XML BPMN 2.0 con DI; importable en [bpmn.io](https://demo.bpmn.io/), Camunda Modeler, draw.io o cualquier herramienta BPMN 2.0 |
| `equipo-desarrollo-it.svg` | Diagrama vectorial listo para presentar, imprimir o incrustar en documentación |
| `equipo-desarrollo-it.png` | Render PNG (3220 × 1080) para vista rápida; es una captura manual y el generador Go no lo regenera (la CI valida su firma, CRC, dimensiones y ausencia de metadatos, no la sincronización visual con el SVG) |
| `gen/main.go` | Generador único que produce el `.bpmn` y el `.svg` a partir del modelo |

## Estructura del proceso

**Pool «Negocio / Cliente» (colaboración externa)**
- Start `Necesidad de negocio` → Send Task `Solicitar iniciativa` → (mensaje) → inicio del proceso IT.
- Intermediate Message Catch `Recibir entrega` → End `Beneficio validado`.

**Pool «Equipo de Desarrollo IT» (4 carriles)**
- **Producto (PO / Analista):** recepción de la solicitud → refinamiento de historia y criterios de aceptación → decisión `¿Priorizada?` (No → `Aparcada en backlog`) → al final, `Validar resultado y comunicar entrega` → `Iniciativa cerrada`.
- **Desarrollo:** análisis técnico y estimación → decisión `¿Viable?` (No → vuelve a refinar) → diseño → implementación → PR y revisión de código → pipeline CI (build, tests, SAST) → decisión `¿Revisión y CI OK?` (No → vuelve a implementar).
- **Calidad (QA):** pruebas funcionales, regresión y UAT en staging → decisión `¿Aceptado?` (No → registrar defectos → vuelve a implementar).
- **DevOps / SRE:** despliegue a producción blue/green → verificación de salud y monitoreo → decisión `¿Incidente?` (Sí → rollback/hotfix y fin con `Release revertida (postmortem)`; No → validación y comunicación al negocio).

**Flujos de mensaje:** `Solicitud de iniciativa` y `Notificación de entrega` conectan ambos pools.

## Regenerar

```bash
cd docs/bpmn
go run gen/main.go .
```

Para actualizar el PNG con un navegador headless (ejemplo con Firefox; usa un
perfil temporal):

```bash
tmp="$(mktemp -d)"
MOZ_HEADLESS=1 firefox --headless --no-remote \
  --profile "$tmp" --window-size=3220,1080 \
  --screenshot "$PWD/equipo-desarrollo-it.png" \
  "file://$PWD/equipo-desarrollo-it.svg"
rm -rf "$tmp"
```

Edita `gen/main.go` para cambiar textos, carriles, nodos o coordenadas; el SVG y el BPMN se mantienen sincronizados. El PNG es una captura manual del SVG: si cambias el diagrama, vuelve a generarlo o indícalo en el PR.
