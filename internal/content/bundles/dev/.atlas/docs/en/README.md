# Harness documentation (internal)

> This folder is for **maintainers and contributors** of the content bundle, not for projects that
> consume it. The engine is `atlasctl`; this repository supplies content.

## What the bundle is

A portable set of instructions, procedures, host templates, profiles and stack data. The engine
materializes it into a project and keeps it updated; the content does not run by itself.

It is agnostic of domain, architecture, host tool and stack.

## Components

| Path | What it is |
|---|---|
| `AGENTS.md` | Base project contract. |
| `.atlas/agents/` | Canonical role prompts, without host frontmatter. |
| `.atlas/hosts/<host>/` | Host configuration templates. |
| `.atlas/docs/` | Internal harness documentation. |
| `.atlas/packs/` | Optional procedural content. |
| `.atlas/profiles/` | Stack data: commands, paths, quality and QA. |
| `.atlas/PLACEHOLDERS.md` | Closed placeholder contract. |
| `.agents/skills/` | Portable procedures loaded on demand. |
| `docs/harness/` | User guides for people adopting the bundle. |

## How it works

```text
atlasctl create / adopt
  → configure
  → apply
  → check / doctor
```

- `create` and `adopt` resolve the project identity, host, language, layout, profile and bundles.
- `apply` materializes the embedded content and resolves the project placeholders.
- `check` reports pending setup, drift, hooks and the dispatcher without writing.
- `doctor` reports host evidence, hooks, the spec adapter, layout, profile and versions.
- `profile detect` writes stack data under `.atlas/profiles/`.
- `migrate` converts schema v1 to v2 and keeps a backup under `.atlas/backups/`.

The engine owns `.atlas/state.json`, `.atlas/manifest.json` and the host adapters. They are not edited
by hand.

## Layers

| Layer | Owner | On update |
|---|---|---|
| `base` | engine | Replaced when the disk matches the manifest; modified content is reported and kept. |
| `overrides` | adopter | Never overwritten. |
| `generated` | engine | Regenerated. |
| `owned` | adopter | Never touched. |

## Principles

1. **Single source of truth**: `AGENTS.md` for the project contract; OpenSpec specs for behavior; ADRs
   for decisions.
2. **Procedures on demand**: skills load only when their trigger matches.
3. **No hidden stack**: commands and paths come from a profile.
4. **No architecture mandate**: each project declares its stance.
5. **Deterministic content**: placeholders are closed; unknown values are TBD or N/A, never invented.
6. **Reversible updates**: `apply` is idempotent and reports divergence instead of overwriting work.

## Where to go

- Prompt quality standard: [`prompt-standards.md`](prompt-standards.md)
- Extend the harness: [`extending.md`](extending.md)
- Update a project: [`../../../docs/harness/en/UPDATE.md`](../../../docs/harness/en/UPDATE.md)
- Quickstart: [`../../../docs/harness/en/QUICKSTART.md`](../../../docs/harness/en/QUICKSTART.md)
- Host differences: [`../../../docs/harness/en/COMPATIBILITY.md`](../../../docs/harness/en/COMPATIBILITY.md)
