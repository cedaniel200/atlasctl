# Ejecución en paralelo (experimental)

> La ejecución en paralelo **no forma parte del motor 0.6**. Este payload no tiene un runner de eventos
> ni un validador. El procedimiento es manual; la automatización es TBD.

## Cuándo

Úsalo solo para cambios independientes que no toquen los mismos archivos. Termina o archiva los
cambios abiertos primero.

## Flujo manual

1. Crea un worktree por cambio desde la rama base:

   ```bash
   git worktree add .worktrees/<cambio> -b feature/<cambio>
   ```

2. Trabaja en cada worktree con el ciclo normal de cambio.
3. Ejecuta `atlasctl check` dentro del worktree que tenga el estado del proyecto antes de cerrar. El
   estado es por checkout; no copies `.atlas/state.json` entre worktrees.
4. Integra los cambios de uno en uno; resuelve los conflictos a mano.
5. Elimina los worktrees al terminar.

## Qué falta

- Un registro de eventos o coordinador compartido: TBD.
- Validación automática de una ejecución paralela: TBD.
- El antiguo `.atlas/run/` y su validador no forman parte de este payload.

No afirmes que una ejecución está coordinada cuando solo son worktrees independientes.
