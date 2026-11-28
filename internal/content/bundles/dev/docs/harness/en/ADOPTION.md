# ADOPTION — existing project

> For repositories with code and history. The engine **never replaces `owned` or `overrides` content**
> and reports a divergent `base` instead of overwriting it.

## Before you start

1. **Clean tree**: `git status --porcelain` must be empty.
2. **Own branch**: create `chore/adopt` (or a `.worktrees/adopt` worktree). Do not run on the default
   branch.
3. **Backup**: version control is the backup for adoption. If the project is schema v1, run
   `atlasctl migrate` first; it writes a backup under `.atlas/backups/<date>/`.

## Choose the path

| Project state | Command |
|---|---|
| No `.atlas/state.json` | `atlasctl adopt` |
| `.atlas/state.json` and manifest in schema v1 | `atlasctl migrate`, then `configure`/`apply` |
| Already adopted in schema v2 | `atlasctl configure` or `apply` |

## 1. Adopt

```bash
atlasctl adopt
```

The command resolves identity, host, language, layout, profile and bundles. It writes the engine state,
the manifest and the generated host adapters. It does not invent project values: missing identity stays
pending or must be supplied with flags.

The engine does not move the project's specs, ADRs or documentation. Those are `owned` content.

## 2. Project rules

- `AGENTS.md` is the base contract.
- `docs/project-context.md` is the **owned** template for project-specific rules: architecture,
  conventions, restrictions, do-not-touch and exceptions.
- Existing specs, ADRs and docs stay in the project; do not copy them into the bundle.

## 3. Validate

```bash
atlasctl check
atlasctl doctor
```

- `check` reports pending setup, drift, hooks and the dispatcher.
- `doctor` reports host/evidence, hooks, spec adapter, layout, profile and versions.
- If a profile is missing, `atlasctl profile detect` proposes one.

## 4. Review and merge

Review the `chore/adopt` diff. The engine owns `.atlas/state.json`, `.atlas/manifest.json`, host
adapters and hooks. The project owns `AGENTS.md`, `docs/project-context.md`, specs, ADRs and `docs/`.
You merge the branch; the agent does not push or open a PR unless you ask.

## Conflict policy

| Situation | Action |
|---|---|
| Identical file | Keep it. |
| Project file is more complete | Keep the project's; report it. |
| Base content changed | The engine keeps it and reports divergence; move the intentional change to `overrides` or restore the base. |
| Project `AGENTS.md` | Keep the project contract; move project-specific rules to `docs/project-context.md`. |
| Existing README | Keep the project's README. |

## What not to do

- Do not run adoption on the default branch or a shared branch.
- Do not overwrite existing specs, ADRs or business rules.
- Do not copy `.env` or credentials.
- Do not edit the manifest or state by hand.
- Do not force push or rewrite shared history.

## Rollback

Use Git to revert the adoption commit. For a schema migration, restore the copies under
`.atlas/backups/<date>/` if you must return to v1; do not edit the current state to fake a rollback.
