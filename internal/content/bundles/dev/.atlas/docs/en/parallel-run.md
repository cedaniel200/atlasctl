# Parallel run (experimental)

> Parallel runs are **not part of the 0.6 engine**. There is no event runner or validator in this
> payload. The procedure below is manual; automation is TBD.

## When

Use it only for independent changes that do not touch the same files. Finish or archive open changes
first.

## Manual flow

1. Create one worktree per change from the default branch:

   ```bash
   git worktree add .worktrees/<change> -b feature/<change>
   ```

2. Work in each worktree with the normal change cycle.
3. Run `atlasctl check` inside the worktree that owns the project state before closing. Project state
   is per checkout; do not copy `.atlas/state.json` between worktrees.
4. Merge changes one at a time; resolve conflicts manually.
5. Remove the worktrees when done.

## What is missing

- A shared event log or coordinator: TBD.
- Automatic validation of a parallel run: TBD.
- The former `.atlas/run/` and its validator are not part of this payload.

Do not claim that a run is coordinated when it is only a set of independent worktrees.
