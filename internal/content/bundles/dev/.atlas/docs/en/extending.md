# Extending the harness

> This repository is **content** applied by `atlasctl`. Extending it means adding content, not running
> a second tool. After each change, run `atlasctl apply` in a project that consumes the bundle and
> `atlasctl check` to inspect the result.

## Ground rules

- Work on a branch and keep the content deterministic.
- A placeholder may only come from `.atlas/PLACEHOLDERS.md`. Do not invent one.
- Unknown values are `TBD` or `N/A`, never a plausible guess.
- The engine owns state, manifest, host adapters and hooks. Do not edit them by hand.

## Add a skill

1. Create `.agents/skills/<id>/SKILL.md` with `name`, `description` and `license` frontmatter.
2. Keep the body portable: no host-specific commands, no hidden stack commands.
3. Run `atlasctl apply` and `atlasctl check`.

## Add a role

1. Create `.atlas/agents/<id>.md` with the canonical prompt body only, without host frontmatter.
2. Reference `AGENTS.md` for commands and architecture; do not duplicate them.
3. The engine generates the host adapters with `atlasctl apply`.
4. Run `atlasctl check`; `doctor` reports host evidence if the host is available.

## Add a host

Content provides the templates in `.atlas/hosts/<id>/`. The host strategy and registry live in the
`atlasctl` engine, outside this payload. Adding a new host therefore requires an engine change; the
content-only part is the template directory. The exact engine extension point is TBD here.

## Add a profile

1. Run `atlasctl profile detect` in the target project. It proposes the profile and writes
   `.atlas/profiles/<id>.yaml` as project data after confirmation.
2. Replace `TBD` values with real commands and paths. If a command does not apply, use `N/A`.
3. The profile fields and their placeholders are described in `.atlas/profiles/README.md` and
   `.atlas/PLACEHOLDERS.md`.
4. Run `atlasctl apply` and `atlasctl check`.

A profile is **data**. It does not contain procedures or prompts. A new profile can be added without
changing the engine; adding a new detection marker is an engine change and is TBD.

## Add a pack

A pack is optional procedure content:

```text
.atlas/packs/<id>/
  pack.yaml
  README.md
  skills/<name>/SKILL.md
  agents/<role>.md
  docs/<template>.md
```

Keep commands and paths in the profile, not in the pack. The engine applies published content; pack
activation and registration in 0.6 are TBD. Do not invent a pack command.

## Documentation

User guides live in `docs/harness/<language>/`. Internal guides live in `.atlas/docs/<language>/`.
Keep both languages in sync when a pair exists.

## Verification

There is no Node gate in this repository. The engine's guarantee tests in `atlasctl` validate the
content contract; in a project, `atlasctl check` reports pending setup and drift and `atlasctl doctor`
reports the host, hooks and spec adapter.
