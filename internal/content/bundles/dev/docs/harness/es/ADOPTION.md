# ADOPTION — proyecto existente

> Para repositorios con código e historial. El motor **nunca reemplaza contenido `owned` ni
> `overrides`** y reporta una `base` divergente en vez de sobrescribirla.

## Antes de empezar

1. **Árbol limpio**: `git status --porcelain` debe estar vacío.
2. **Rama propia**: crea `chore/adopt` (o un worktree `.worktrees/adopt`). No lo ejecutes sobre la rama
   base.
3. **Copia**: el control de versiones es la copia de la adopción. Si el proyecto está en esquema v1,
   ejecuta primero `atlasctl migrate`; deja una copia en `.atlas/backups/<fecha>/`.

## Elige el camino

| Estado del proyecto | Comando |
|---|---|
| Sin `.atlas/state.json` | `atlasctl adopt` |
| `.atlas/state.json` y manifiesto en esquema v1 | `atlasctl migrate` y después `configure`/`apply` |
| Ya adoptado en esquema v2 | `atlasctl configure` o `apply` |

## 1. Adopta

```bash
atlasctl adopt
```

El comando resuelve identidad, host, idioma, layout, perfil y bundles. Escribe el estado, el manifiesto
y los adaptadores de host generados. No inventa valores del proyecto: la identidad que falte queda
pendiente o se aporta con banderas.

El motor no mueve las specs, ADRs ni documentación del proyecto. Eso es contenido `owned`.

## 2. Reglas del proyecto

- `AGENTS.md` es el contrato base.
- `docs/project-context.md` es la plantilla **owned** para reglas propias: arquitectura, convenciones,
  restricciones, qué no tocar y excepciones.
- Las specs, ADRs y docs existentes se quedan en el proyecto; no las copies al bundle.

## 3. Valida

```bash
atlasctl check
atlasctl doctor
```

- `check` informa configuración pendiente, deriva, hooks y despachador.
- `doctor` informa host/evidencia, hooks, adaptador de specs, layout, perfil y versiones.
- Si falta el perfil, `atlasctl profile detect` propone uno.

## 4. Revisa y fusiona

Revisa el diff de `chore/adopt`. El motor es dueño de `.atlas/state.json`, `.atlas/manifest.json`, los
adaptadores de host y los hooks. El proyecto es dueño de `AGENTS.md`, `docs/project-context.md`, specs,
ADRs y `docs/`. Tú fusionas la rama; el agente no hace push ni abre PR salvo que se lo pidas.

## Política de conflictos

| Situación | Acción |
|---|---|
| Archivo idéntico | Se conserva. |
| El archivo del proyecto es más completo | Se conserva el del proyecto; se reporta. |
| La base cambió | El motor la conserva y reporta divergencia; mueve el cambio intencional a `overrides` o restaura la base. |
| `AGENTS.md` del proyecto | Conserva el contrato del proyecto; mueve las reglas propias a `docs/project-context.md`. |
| README existente | Conserva el README del proyecto. |

## Qué no hacer

- No adoptes sobre la rama base ni una rama compartida.
- No sobrescribas specs, ADRs ni reglas de negocio existentes.
- No copies `.env` ni credenciales.
- No edites el manifiesto ni el estado a mano.
- No hagas force push ni reescribas historial compartido.

## Rollback

Usa Git para revertir el commit de adopción. Si hubo migración de esquema, restaura las copias de
`.atlas/backups/<fecha>/` si necesitas volver a v1; no edites el estado actual para simular un rollback.
