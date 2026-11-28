# QUICKSTART — proyecto nuevo

> **ATLAS** es contenido para desarrollo de software con IA y SDD. El repositorio lo consume
> `atlasctl`; no lo clones como proyecto.

## Requisitos

- `atlasctl` en `PATH`.
- Git.
- Una herramienta anfitriona: OpenCode, Claude Code, Cursor o Codex.
- OpenSpec CLI si el proyecto usa el adaptador `openspec`.
- Docker, Context7 o Engram solo si el proyecto los usa.

El arnés no requiere Node.

## 1. Crea el proyecto

```bash
mkdir mi-proyecto
cd mi-proyecto
atlasctl create
```

`create` pregunta la identidad (`name`, `description`, `domain`, `base package` opcional), host,
idioma, rutas de documentación y decisiones, y bundles. El nombre toma el directorio por defecto.

En no interactivo, las banderas equivalentes incluyen:

```bash
atlasctl create \
  --host opencode \
  --name mi-proyecto \
  --description "Descripción en una línea" \
  --domain "Dominio de negocio" \
  --package "N/A" \
  --bundle dev
```

La identidad obligatoria que falte queda pendiente; no se inventa.

## 2. Configura y verifica

```bash
atlasctl configure      # host, idioma, layout, bundles
atlasctl profile detect # propone/escribe el perfil de stack como dato
atlasctl apply          # materializa o actualiza el contenido
atlasctl check          # pendientes, deriva, hooks y despachador
atlasctl doctor         # host, hooks, adaptador de specs, layout, perfil y versiones
```

`apply` resuelve los marcadores cerrados de `AGENTS.md` y del resto del contenido. Si un marcador
obligatorio no tiene valor, se detiene sin escribir.

## 3. Revisa el resultado

- `atlasctl check` no debería reportar deriva inesperada.
- `atlasctl doctor` debe mostrar el host y el adaptador de specs esperados.
- El proyecto es dueño de `AGENTS.md` y `docs/project-context.md`; edítalos si las reglas propias
  difieren.
- El motor es dueño de `.atlas/state.json`, `.atlas/manifest.json`, los adaptadores y los hooks.

## 4. Primer cambio

1. **Explorar** — describe la idea; el `analyst` la aclara.
2. **Proponer** — `proposal`, `specs`, `design`, `adr` y `tasks` con tu aprobación.
3. **Implementar** — el `engineer` aplica TDD por tarea.
4. **QA** — el `qa-analyst` ejecuta los escenarios funcionales.
5. **Revisar** — el `reviewer` comprueba arquitectura, seguridad y calidad.
6. **Cerrar** — documentación y pull request; mergeas tú.

## Actualizar

Usa `atlasctl apply`; consulta [`UPDATE.md`](UPDATE.md). Un proyecto v1 usa primero
`atlasctl migrate`, que deja una copia en `.atlas/backups/`.

## Problemas comunes

| Síntoma | Causa probable | Solución |
|---|---|---|
| `atlasctl: command not found` | Binario fuera de `PATH` | Instala el binario publicado. |
| `check` reporta configuración pendiente | Falta identidad u otra respuesta | Ejecuta `atlasctl configure`. |
| Un marcador obligatorio falla | El proyecto no tiene valor para él | Rellénalo en el estado/perfil o configura el proyecto. |
| Falta el perfil | No hay `.atlas/profiles/<id>.yaml` | Ejecuta `atlasctl profile detect`. |
| El adaptador de OpenSpec falla | CLI fuera de `PATH` o raíz ausente | Instala el CLI o configura el motor de specs. |

## Siguiente

- Proyecto existente → [`ADOPTION.md`](ADOPTION.md)
- Actualizar → [`UPDATE.md`](UPDATE.md)
- Calidad → [`QUALITY.md`](QUALITY.md)
- Diferencias por host → [`COMPATIBILITY.md`](COMPATIBILITY.md)
- Extender el arnés → [`../../../.atlas/docs/es/extending.md`](../../../.atlas/docs/es/extending.md)
