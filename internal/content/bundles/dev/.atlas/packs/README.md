# Optional packs

A pack groups **procedural knowledge** —skills and agents— that cannot be expressed as a command or a
path. It is optional: without a pack, the agent uses the profile and the core process.

**There is no base catalog.** A pack exists only if the project or bundle provides its content under
`.atlas/packs/`. Content is copied/published by the engine; creation is manual in 0.6 (there is no
`crear-pack` script).

## Admission rule

Before creating a pack, classify the knowledge:

| Type | Example | Where it goes |
|---|---|---|
| **Workflow** (invariant across stacks) | how to propose, do TDD, review | **Core** |
| **Configuration data** | test command, port, paths, CRAP threshold | **Profile** (`.atlas/profiles/`) |
| **Technology procedure** | how to measure CRAP in Gradle, React testing patterns, MASVS checklist | **Pack** |

> If the “pack” would only contain commands and paths, **it is not a pack: it is a profile**.

## Structure

```text
.atlas/packs/<pack>/
  pack.yaml
  README.md
  skills/<name>/SKILL.md
  agents/<role>.md
  docs/<template>.md
```

```yaml
# pack.yaml
name: <id>
version: 0.1.0
description: <text>
requires: []          # profiles or packs it depends on
skills: []            # skill ids included
agents: []            # roles included
notes: |
  Pack adjustments or warnings.
```

- Each skill keeps its `license` and is registered in `THIRD-PARTY-NOTICES.md`.
- A pack version is independent from the content version.
- Pack activation and registration in 0.6 are **TBD**. Do not invent a pack command or claim that the
  engine copies pack files automatically.

## Verification

This payload has no Node gate. Review `pack.yaml`, the skills and the agents; the engine's guarantee
tests validate the content contract, and `atlasctl check` reports project state. If a pack references a
command or path that is not in a profile, fix the content; do not invent a value.

## What a pack is NOT

- It is not a copy of the profile (that is data).
- It is not a core variant (that is duplication).
- It is not required for any stack: if it does not exist, ATLAS keeps working.
