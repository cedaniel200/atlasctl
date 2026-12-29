# COMPATIBILITY — hosts, hooks y plataformas

> Si no existe una solución simple y verificable, documenta la limitación; no la fuerces.

## Hosts soportados

El registro del motor reconoce hoy OpenCode, Claude Code, Cursor y Codex. El contenido aporta las
plantillas de `.atlas/hosts/<host>/`; la estrategia y el renderizado de adaptadores viven en el motor
`atlasctl`. Añadir un host requiere un cambio del motor; la parte de contenido es el directorio de
plantillas.

| Capacidad | OpenCode | Claude Code | Cursor | Codex |
|---|---|---|---|---|
| Instrucciones | `AGENTS.md` | `CLAUDE.md` → `AGENTS.md` | `AGENTS.md` | `AGENTS.md` |
| Skills canónicas | `.agents/skills/` | `.agents/skills/` | `.agents/skills/` | `.agents/skills/` |
| Adaptadores de rol | `.opencode/agents/` | `.claude/agents/` | `.cursor/agents/` | Sin subagentes |
| Config del host | `.atlas/hosts/opencode/` | `.atlas/hosts/claude/` (TBD) | `.atlas/hosts/cursor/` (TBD) | `.atlas/hosts/codex/` (TBD) |
| Hooks Git | `.atlas/hooks/` vía `core.hooksPath` | igual | igual | igual |

Los adaptadores los genera `atlasctl apply` desde `.atlas/agents/`. No edites los generados a mano;
cambia el prompt canónico y vuelve a aplicar.

## Diferencias conocidas

| Área | Limitación | Mitigación |
|---|---|---|
| Codex | Sin subagentes | Los roles se emulan con `AGENTS.md` y el anuncio de rol. |
| Cursor | Permisos/frontmatter propios pueden diferir | Mantén el cuerpo canónico neutral; el adaptador añade frontmatter. |
| Instrucciones anidadas | Cada host descubre `AGENTS.md` anidados de forma distinta | El contrato core va en la raíz; las reglas anidadas son del proyecto. |
| Skills | Algunos hosts autoinvocan; otros usan comando | El cuerpo de la skill no depende de la sintaxis del comando. |
| Schema de OpenSpec | El payload ya no vendorea `openspec/schemas/` | El proyecto o el CLI de OpenSpec es dueño de su schema; el detalle es TBD por proyecto. |
| Comandos de OpenSpec | Los wrappers dependen de la versión del CLI | Regenera con el CLI cuando haga falta; el motor delega en él. |
| Windows | Los symlinks pueden requerir modo desarrollador | Usa copia estática o activa el modo desarrollador; `atlasctl` es multiplataforma. |
| MCP | No es portable entre hosts | Configúralo por host; nunca versiones credenciales. |
| Hooks de agente | No existen en todos los hosts | El flujo core no depende de hooks de agente. |

## Hooks

Los hooks Git viven en `.atlas/hooks/` y se conectan con `core.hooksPath`. El motor reconcilia el
despachador en `apply`; `atlasctl doctor` informa de la ruta, el despachador y `guards.d`.

- Una ruta de hooks de otra herramienta se reporta y nunca se cambia; para encadenarla, tu hook llama
  a `.atlas/hooks/pre-commit` al final.
- Sin repositorio Git, los hooks no pueden estar activos; `doctor` lo dice.
- No hacen falta scripts Node.

## MCP

Cada host declara MCP en su propia configuración. `Context7` es una integración opcional para verificar
documentación; las consultas van a un servicio externo, así que nunca incluyas código propietario,
secretos ni datos personales.

## Notas de plataforma

- `atlasctl` es un binario compilado; el contenido no requiere Node ni un procedimiento POSIX.
- Usa Git Bash/WSL o PowerShell para los comandos del proyecto declarados en `AGENTS.md`; esos comandos
  son datos del proyecto, no un requisito del arnés.
- Conserva LF/CRLF según el proyecto; el motor normaliza los hashes a LF.
