# Updating the harness

> ATLAS content is applied by `atlasctl` from the embedded bundle. Updating is explicit and never
> destructive.

## When

- A new `atlasctl` or content version is available.
- Finish or archive the current change first; do not update mid-change.

## What you need

- An adopted project with `.atlas/state.json` and `.atlas/manifest.json` in schema v2.
- The `atlasctl` binary on `PATH`. No Node runtime, no template clone and no network are required.

## The layer model

| Layer | Owner | On `apply` |
|---|---|---|
| `base` | engine | Replaced only when the disk matches the manifest. A modified base is kept and reported as divergent. |
| `overrides` | adopter | Never overwritten. Its hash is the base it was written on. |
| `generated` | engine | Regenerated from the state and the snapshot. |
| `owned` | adopter | Never touched. |

There are no conflict files. A divergent `base` is reported and kept; move an intentional change to
`overrides` or restore the base. `generated` content is engine-owned and is regenerated.

## Steps

1. If the project is still in schema v1, run `atlasctl migrate` first. It asks for confirmation,
   writes a backup under `.atlas/backups/<date>/` and stops without writing if the state or manifest
   is incomplete or contradictory.
2. Take a baseline with `atlasctl check`. It reports pending setup and drift without writing.
3. From the project root, run `atlasctl apply`. It uses the embedded snapshot; it does not download
   a template.
4. Read the report: updated, conserved, divergent and pruned files.
   - `base` intact → updated to the new content.
   - `base` modified → kept and reported; the human decides.
   - `generated` → regenerated.
   - `owned` and `overrides` → untouched.
5. Run `atlasctl check` again. Use `atlasctl doctor` to inspect the host, hooks, spec adapter and CLI.
6. Commit: `chore(harness): update to <version>`.

## Configuration and data

- `atlasctl configure` changes host, language, layout and bundles; it reuses the same plan and does
  not rewrite `owned` or `overrides`.
- `atlasctl profile detect` writes `.atlas/profiles/<id>.yaml` as project data. It refuses to
  overwrite an existing profile without `--force`.
- `atlasctl apply` reconciles the hook dispatcher. `atlasctl doctor` reports `core.hooksPath`,
  the dispatcher and `guards.d`; a hooks path owned by another tool is reported and never changed.
  To chain it, have your hook (for example `.githooks/pre-commit`) call `.atlas/hooks/pre-commit` at
  the end.

## What it does not do

- It does not use the network, clone a template or run Node scripts.
- It does not overwrite `owned` or `overrides`.
- It does not invent commands, paths or profile values: unknown data is `TBD` or `N/A`.

## Rollback

The migration backup is in `.atlas/backups/<date>/`. Repeated applications are idempotent; use
version control to revert content changes. Divergent base files are kept, so an update never silently
discards local work.

## For agents

Use `atlasctl apply` and `atlasctl check`. Do not improvise hashes, do not edit the manifest by hand
and do not recreate deleted content.
