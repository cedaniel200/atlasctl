---
name: update-harness
description: Use when the user asks to update the template, the harness or the bundle content (any language: "update the template", "actualiza el arnés", "mettre à jour le template", "template aktualisieren"). Applies the layer model with atlasctl and reports divergence.
license: MIT
---

# Update the harness

Bring a new content version into an adopted project. **It never overwrites `owned` or `overrides` and
never creates conflict files.**

## When

- The user asks to update the harness/bundle, or a new `atlasctl`/content version exists.
- Not mid-change: finish or archive first.
- **Trigger phrases may arrive in any language** — match the intent.

## Check first

1. `.atlas/state.json` and `.atlas/manifest.json` must exist and be schema v2.
2. If they are v1, run `atlasctl migrate` first. It asks for confirmation and writes a backup under
   `.atlas/backups/<date>/`; it stops without writing if the state or manifest is incomplete.
3. Run `atlasctl check` for a baseline.

## Update

From the project root:

```bash
atlasctl apply
```

`apply` uses the content embedded in `atlasctl`; it does not clone a template or use the network.

| Layer | Owner | On `apply` |
|---|---|---|
| `base` | engine | Replaced when the disk matches the manifest; a modified base is kept and reported as divergent. |
| `overrides` | adopter | Never overwritten; its hash is the base it was written on. |
| `generated` | engine | Regenerated from state and snapshot. |
| `owned` | adopter | Never touched. |

There are no conflict files. A divergent `base` is reported and kept; the human decides whether to
move the change to `overrides` or restore the base. `generated` content is engine-owned.

## Validate

```bash
atlasctl check
atlasctl doctor
```

- `check` reports pending setup, drift, hooks and the dispatcher.
- `doctor` reports host evidence, hooks, the spec adapter, layout, profile and versions.
- If a profile is needed and missing, `atlasctl profile detect` proposes one and writes
  `.atlas/profiles/<id>.yaml` as project data.

## Commit

```bash
git add .
git commit -m "chore(harness): update to <version>"
```

Report updated, conserved, divergent and pruned files. Do not edit the manifest or state by hand.

## Rules

- Do not overwrite `owned` or `overrides`.
- Do not invent hashes, commands or profile values.
- Do not run `apply --prune` unless the human explicitly asked for pruning.
- Packs are optional procedure content; activation and registration in 0.6 are TBD. Do not invent a
  pack command.
- Human guide: `{{DOCS_PATH}}/harness/en/UPDATE.md` (or `{{DOCS_PATH}}/harness/es/UPDATE.md`).
