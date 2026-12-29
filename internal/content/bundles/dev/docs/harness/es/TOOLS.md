# TOOLS — herramientas, MCP e integraciones

> Todo lo de aquí es opcional excepto `atlasctl`; el CLI de OpenSpec solo es necesario si el proyecto
> usa el adaptador `openspec`. El bundle funciona sin MCP, memoria ni Docker.

## Configuración por host

| Capacidad | OpenCode | Claude Code | Cursor | Codex |
|---|---|---|---|---|
| Instrucciones | `AGENTS.md` + `opencode.json` | `CLAUDE.md` → `@AGENTS.md` | `AGENTS.md` | `AGENTS.md` |
| Skills | `.agents/skills/` | `.agents/skills/` | `.agents/skills/` | `.agents/skills/` |
| Agentes | `.opencode/agents/` | `.claude/agents/` | `.cursor/agents/` | Sin subagentes |
| MCP | `opencode.json` → `mcp` | Configuración de Claude | Configuración de Cursor | Configuración de Codex |
| Modelo | Configuración del host | Configuración del host | Configuración del host | Configuración del host |

El motor (`atlasctl apply`) genera los adaptadores desde `.atlas/agents/`. Si el proyecto usa OpenSpec,
su CLI genera los wrappers de comandos; no se mantienen a mano.

## Context7 (MCP de documentación)

**Para qué:** verificar APIs, versiones y sintaxis antes de proponer o usar una librería.

| Host | Configuración |
|---|---|
| OpenCode | Bloque `mcp.context7` en `opencode.json` (incluido en la plantilla de host) |
| Claude Code | Añade el servidor MCP remoto `https://mcp.context7.com/mcp` |
| Cursor | Añade el servidor MCP en su configuración |
| Codex | Añade el servidor MCP en su configuración |

**Regla del proyecto:** verifica la librería antes de usarla; si no puedes, justifícalo en `design.md`.

⚠️ **Confidencialidad:** las consultas van a un servicio externo. Nunca incluyas código propietario,
secretos ni datos personales.

## Memoria persistente

| Opción | Cuándo |
|---|---|
| **Engram** | Recomendada si dudas: memoria local más sincronización Git |
| Otra | Mem0, Letta o la memoria nativa del host |
| Ninguna | El flujo sigue funcionando; el resumen va al chat y al PR |

- `.engram/` **no se versiona** por defecto.
- Si sincronizas entre máquinas, decide antes qué se comparte.
- La memoria puede contener contexto sensible: nunca guardes secretos.

## gitleaks (secretos)

Es un **hook de Git**, no un hook de agente. El motor gestiona `.atlas/hooks/` y `core.hooksPath`;
`atlasctl doctor` informa del estado de la ruta. Un guard del proyecto va en
`.atlas/hooks/guards.d/`; no reemplaces el despachador generado.

```bash
brew install gitleaks
```

El guard bloquea el commit si detecta secretos. Si gitleaks no está instalado, el guard debería omitirse
y reportarlo, no romper todos los commits. El contenido exacto del guard es del proyecto; es TBD si el
proyecto no lo ha añadido.

## Graphify (grafo de conocimiento)

Opcional y específico de un host. Indexa el código y permite consultas de arquitectura.

- No es necesario para el flujo.
- Se configura como plugin del host.
- Los artefactos generados no se editan a mano.

## MCP de base de datos

Útil para inspeccionar datos durante QA o análisis.

- Usa credenciales de **solo lectura**.
- Apunta a **datos de desarrollo**, nunca a producción.
- No versiones la cadena de conexión: usa `.env` (ignorado) o la configuración local del host.

## Confidencialidad

Antes de conectar cualquier herramienta externa, lee [`SECURITY.md`](../../../SECURITY.md):

- Qué datos salen del repositorio.
- Qué se persiste.
- Cuál es tu responsabilidad.

## Problemas comunes

| Síntoma | Solución |
|---|---|
| Context7 no responde | Comprueba la red y la URL MCP; el flujo puede continuar sin él. |
| La memoria no persiste | Comprueba la configuración del host y que `.engram/` existe. |
| gitleaks no se ejecuta | Revisa `atlasctl doctor`; puede faltar el guard del proyecto en `.atlas/hooks/guards.d/`. |
| Codex no invoca una skill | Usa `$name` o `/skills`; no hay subagentes. |
| Faltan comandos de OpenSpec | Usa el CLI de OpenSpec para generar sus wrappers, si el proyecto lo usa. |
