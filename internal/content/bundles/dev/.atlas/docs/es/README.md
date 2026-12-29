# Documentación del arnés (interna)

> Esta carpeta es para **mantenedores y contribuidores** del contenido del bundle, no para los
> proyectos que lo consumen. El motor es `atlasctl`; este repositorio aporta el contenido.

## Qué es el bundle

Un conjunto portable de instrucciones, procedimientos, plantillas de host, perfiles y datos de stack.
El motor lo materializa en un proyecto y lo mantiene actualizado; el contenido no se ejecuta solo.

Es agnóstico de dominio, arquitectura, herramienta anfitriona y stack.

## Componentes

| Ruta | Qué es |
|---|---|
| `AGENTS.md` | Contrato base del proyecto. |
| `.atlas/agents/` | Prompts canónicos de rol, sin frontmatter de host. |
| `.atlas/hosts/<host>/` | Plantillas de configuración por host. |
| `.atlas/docs/` | Documentación interna del arnés. |
| `.atlas/packs/` | Contenido procedimental opcional. |
| `.atlas/profiles/` | Datos de stack: comandos, rutas, calidad y QA. |
| `.atlas/PLACEHOLDERS.md` | Contrato cerrado de marcadores. |
| `.agents/skills/` | Procedimientos portables bajo demanda. |
| `docs/harness/` | Guías para las personas que adoptan el bundle. |

## Cómo funciona

```text
atlasctl create / adopt
  → configure
  → apply
  → check / doctor
```

- `create` y `adopt` resuelven identidad, host, idioma, layout, perfil y bundles.
- `apply` materializa el contenido embebido y resuelve los marcadores del proyecto.
- `check` informa configuración pendiente, deriva, hooks y despachador sin escribir.
- `doctor` informa host y evidencia, hooks, adaptador de specs, layout, perfil y versiones.
- `profile detect` escribe datos de stack en `.atlas/profiles/`.
- `migrate` convierte el esquema v1 a v2 y deja una copia en `.atlas/backups/`.

El motor es dueño de `.atlas/state.json`, `.atlas/manifest.json` y los adaptadores de host. No se
editan a mano.

## Capas

| Capa | Dueño | Al actualizar |
|---|---|---|
| `base` | motor | Se reemplaza si el disco coincide con el manifiesto; lo modificado se reporta y se conserva. |
| `overrides` | adoptante | Nunca se sobrescribe. |
| `generated` | motor | Se regenera. |
| `owned` | adoptante | Nunca se toca. |

## Principios

1. **Fuente única**: `AGENTS.md` para el contrato; specs de OpenSpec para el comportamiento; ADRs para
   las decisiones.
2. **Procedimientos bajo demanda**: las skills se cargan solo cuando su trigger coincide.
3. **Sin stack oculto**: comandos y rutas vienen de un perfil.
4. **Sin arquitectura impuesta**: cada proyecto declara la suya.
5. **Contenido determinista**: los marcadores son cerrados; lo desconocido es TBD o N/A, nunca inventado.
6. **Actualizaciones reversibles**: `apply` es idempotente y reporta divergencia en vez de sobrescribir.

## Dónde ir

- Estándar de calidad de prompt: [`prompt-standards.md`](prompt-standards.md)
- Extender el arnés: [`extending.md`](extending.md)
- Actualizar un proyecto: [`../../../docs/harness/es/UPDATE.md`](../../../docs/harness/es/UPDATE.md)
- Inicio rápido: [`../../../docs/harness/es/QUICKSTART.md`](../../../docs/harness/es/QUICKSTART.md)
- Diferencias por host: [`../../../docs/harness/es/COMPATIBILITY.md`](../../../docs/harness/es/COMPATIBILITY.md)
