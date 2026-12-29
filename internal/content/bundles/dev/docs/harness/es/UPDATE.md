# Actualizar el arnés

> El contenido de ATLAS lo aplica `atlasctl` desde el bundle embebido. Actualizar es explícito y
> nunca destructivo.

## Cuándo

- Hay una versión nueva de `atlasctl` o del contenido.
- Termina o archiva el cambio actual primero; no actualices a mitad de un cambio.

## Qué necesitas

- Un proyecto adoptado con `.atlas/state.json` y `.atlas/manifest.json` en esquema v2.
- El binario `atlasctl` en `PATH`. No hace falta Node, ni clonar el template, ni red.

## El modelo de capas

| Capa | Dueño | En `apply` |
|---|---|---|
| `base` | motor | Se reemplaza solo si el disco coincide con el manifiesto. Una base modificada se conserva y se reporta como divergente. |
| `overrides` | adoptante | Nunca se sobrescribe. Su hash es la base sobre la que se escribió. |
| `generated` | motor | Se regenera desde el estado y el snapshot. |
| `owned` | adoptante | Nunca se toca. |

No hay archivos de conflicto. Una `base` divergente se reporta y se conserva; mueve el cambio
intencional a `overrides` o restaura la base. El contenido `generated` es del motor y se regenera.

## Pasos

1. Si el proyecto sigue en esquema v1, ejecuta `atlasctl migrate`. Pide confirmación, escribe una
   copia en `.atlas/backups/<fecha>/` y se detiene sin escribir si el estado o el manifiesto están
   incompletos o son contradictorios.
2. Toma una línea base con `atlasctl check`. Informa configuración pendiente y deriva sin escribir.
3. Desde la raíz del proyecto, ejecuta `atlasctl apply`. Usa el snapshot embebido; no descarga el
   template.
4. Lee el informe: archivos actualizados, conservados, divergentes y podados.
   - `base` intacta → se actualiza al contenido nuevo.
   - `base` modificada → se conserva y se reporta; decide el humano.
   - `generated` → se regenera.
   - `owned` y `overrides` → no se tocan.
5. Ejecuta `atlasctl check` de nuevo. Usa `atlasctl doctor` para inspeccionar host, hooks, adaptador
   de specs y CLI.
6. Commit: `chore(arnes): actualizar a <versión>`.

## Configuración y datos

- `atlasctl configure` cambia host, idioma, layout y bundles; reutiliza el mismo plan y no reescribe
  `owned` ni `overrides`.
- `atlasctl profile detect` escribe `.atlas/profiles/<id>.yaml` como dato del proyecto. Se niega a
  sobrescribir un perfil existente sin `--force`.
- `atlasctl apply` reconcilia el despachador de hooks. `atlasctl doctor` informa de
  `core.hooksPath`, el despachador y `guards.d`; una ruta de hooks de otra herramienta se reporta y
  nunca se cambia. Para encadenarla, haz que tu hook (por ejemplo `.githooks/pre-commit`) llame a
  `.atlas/hooks/pre-commit` al final.

## Qué no hace

- No usa la red, no clona un template ni ejecuta scripts Node.
- No sobrescribe `owned` ni `overrides`.
- No inventa comandos, rutas ni valores de perfil: lo desconocido es `TBD` o `N/A`.

## Rollback

La copia de la migración está en `.atlas/backups/<fecha>/`. Las aplicaciones repetidas son
idempotentes; usa el control de versiones para revertir cambios de contenido. Las bases divergentes
se conservan, así que una actualización nunca descarta trabajo local en silencio.

## Para agentes

Usa `atlasctl apply` y `atlasctl check`. No improvises hashes, no edites el manifiesto a mano y no
recrees contenido retirado.
