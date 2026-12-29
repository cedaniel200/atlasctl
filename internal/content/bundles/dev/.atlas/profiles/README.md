# Stack profiles

A profile is **data**, not procedure: it describes how a stack is built, run and validated.
**There is no catalog**: the engine writes only the profile the project needs, and the user validates
the commands.

## How it is created

```bash
atlasctl profile detect          # propose; reads the repository
atlasctl profile detect --write  # write after confirmation in non-interactive use
atlasctl profile detect --force  # overwrite an existing profile after confirmation
```

1. `profile detect` proposes a profile from the project markers and shows the evidence.
2. With `--write` or after confirmation, it writes `.atlas/profiles/<id>.yaml` as project data and
   updates `state.profile`.
3. Fill the `TBD` values with real commands and paths; if a command does not apply, use `N/A`.
4. Run `atlasctl apply` and `atlasctl check`.

A profile can also be created by copying `_templates/profile.yaml` manually. There is no generator
script in this payload.

## Why they exist

Without profiles, every stack would repeat the same commands in every project. With profiles,
**any stack is supported** with ~40 lines of YAML; packs are reserved for real procedural knowledge.

## Profile or pack: how to decide

| You need… | It goes in… | Example |
|---|---|---|
| How the stack runs | **Profile** + stack | `./gradlew build`, `npm test`, port, health |
| How to do something with a technology | **Pack** | testing Spring controllers, MASVS checklist |
| A workflow rule for everyone | **Core** | TDD, small PR, gates |

**Example — Spring Boot:**

- **Profile `java-gradle` + stack:** build/test/run commands, `8080`, `/actuator/health` (data).
- **Pack `spring-boot` (optional):** testing, security and observability conventions (procedure).

## Schema

```yaml
name: <id>                     # kebab-case, matches the file name
description: <text>

stack:
  language: <language>
  runtime: <runtime>
  package_manager: <manager>

structure:
  source: <path>
  tests: <path>

commands:                      # executable strings; use "" when not applicable
  install: ""
  build: ""
  run: ""
  test: ""
  test_unit: ""
  lint: ""
  lint_tests: ""
  typecheck: ""
  static_analysis: ""
  quality: ""                  # the gate that must pass before commit
  coverage: ""
  mutation: ""
  crap: ""

quality:
  crap_threshold: 6            # per-method threshold (see docs/harness/<lang>/QUALITY.md)
  coverage_min: null
  tools: []
  suggested: []

qa:
  docker: false
  service_name: ""
  app_port: ""
  health_path: ""
  metrics_path: ""

notes: |
  Manual adjustments or profile warnings.
```

`profile detect` writes the required sections (`name`, `description`, `stack`, `structure`,
`commands`) with `TBD`/`N/A`; add `quality`/`qa` manually when the project needs them.

## Profile placeholders

They are resolved when the profile is **instantiated**. The closed list is in
[`../PLACEHOLDERS.md`](../PLACEHOLDERS.md).

| Placeholder | Field |
|---|---|
| `PACKAGE_MANAGER` | `stack.package_manager` |
| `RUN_APP_COMMAND` | `commands.run` |
| `SERVICE_NAME` | `qa.service_name` |
| `APP_PORT` | `qa.app_port` |
| `HEALTH_PATH` | `qa.health_path` |
| `METRICS_PATH` | `qa.metrics_path` |

A field that does not apply is `""` (never omitted or invented). Project placeholder derivations:
`HEALTH_URL = http://localhost:<APP_PORT><HEALTH_PATH>`.

**Empty ≠ composite:** if `health_path` or `app_port` is `""`, the project receives `HEALTH_URL = N/A`
(never build a URL with an empty path). Same for `metrics_path`/`service_name` → `N/A`.

## Rules

- **Data only.** No instructions for the agent (those are skills).
- **Nothing invented.** If a command is unknown, use `TBD` or `""` plus a note in `notes`; never guess.
- **No framework leaks.** A toolchain profile contains no framework-specific paths or commands:
  those values are placeholders resolved in the project.
- **A profile does not activate packs**: it only reports the recommendation.
- Values are validated by running the command, not by reading documentation.

## Examples and template

- `_templates/profile.yaml` is a **skeleton**. Copy it and edit it, or use `atlasctl profile detect`.
- The template uses generation markers (`{{ID}}`, `{{LANGUAGE}}`, …) that are not profile placeholders;
  they are manual editing aids in this payload.
- `_examples/` contains two **illustrative** profiles: they show the YAML shape, not a catalog.
  If one fits, use it as a reference; do not copy it verbatim.

| File | Illustrates |
|---|---|
| `_templates/profile.yaml` | Skeleton for a profile |
| `_examples/java-gradle.yaml` | JVM toolchain (Gradle, Checkstyle, PIT, CRAP) |
| `_examples/node-ts.yaml` | Node/TS toolchain (lint, typecheck, coverage) |

`_examples/` is reference only. There is no profile-generation script in this payload.
