# QUICKSTART — new project

> **ATLAS** is content for AI-driven development with SDD. The repository is consumed by `atlasctl`;
> do not clone it as the project.

## Requirements

- `atlasctl` on `PATH`.
- Git.
- One host: OpenCode, Claude Code, Cursor or Codex.
- OpenSpec CLI if the project uses the `openspec` adapter.
- Docker, Context7 or Engram only if the project uses them.

No Node runtime is required by the harness.

## 1. Create the project

```bash
mkdir my-project
cd my-project
atlasctl create
```

`create` asks for the project identity (`name`, `description`, `domain`, optional `base package`),
host, language, documentation and decisions paths, and bundles. The name defaults to the directory.

For non-interactive use, the equivalent flags include:

```bash
atlasctl create \
  --host opencode \
  --name my-project \
  --description "One-line description" \
  --domain "Business domain" \
  --package "N/A" \
  --bundle dev
```

Missing required identity stays pending; it is not invented.

## 2. Configure and verify

```bash
atlasctl configure      # host, language, layout, bundles
atlasctl profile detect # propose/write the stack profile as project data
atlasctl apply          # materialize or update the bundle content
atlasctl check          # setup pending, drift, hooks and dispatcher
atlasctl doctor         # host, hooks, spec adapter, layout, profile and versions
```

`apply` resolves the closed placeholders from `AGENTS.md` and the rest of the content. If a required
marker has no value, it stops without writing.

## 3. Review the result

- `atlasctl check` should report no unexpected drift.
- `atlasctl doctor` should show the expected host and spec adapter.
- The project owns `AGENTS.md` and `docs/project-context.md`; edit them when the project rules differ.
- The engine owns `.atlas/state.json`, `.atlas/manifest.json`, host adapters and hooks.

## 4. First change

1. **Explore** — describe the idea; the `analyst` clarifies it.
2. **Propose** — `proposal`, `specs`, `design`, `adr` and `tasks` with your approval.
3. **Implement** — the `engineer` follows TDD per task.
4. **QA** — the `qa-analyst` runs the functional scenarios.
5. **Review** — the `reviewer` checks architecture, security and quality.
6. **Close** — documentation and the pull request; you merge.

## Updating

Use `atlasctl apply`; see [`UPDATE.md`](UPDATE.md). A v1 project uses `atlasctl migrate` first, which
writes a backup under `.atlas/backups/`.

## Common problems

| Symptom | Likely cause | Fix |
|---|---|---|
| `atlasctl: command not found` | Binary not on `PATH` | Install the released binary. |
| `check` reports pending setup | Identity or another answer is missing | Run `atlasctl configure`. |
| A required placeholder fails | The project has no value for it | Fill it in `state`/the profile or configure the project. |
| The profile is missing | No `.atlas/profiles/<id>.yaml` | Run `atlasctl profile detect`. |
| OpenSpec adapter fails | CLI not on `PATH` or root missing | Install the CLI or configure the spec adapter. |

## Next

- Existing project → [`ADOPTION.md`](ADOPTION.md)
- Update → [`UPDATE.md`](UPDATE.md)
- Quality → [`QUALITY.md`](QUALITY.md)
- Host differences → [`COMPATIBILITY.md`](COMPATIBILITY.md)
- Extend the harness → [`../../../.atlas/docs/en/extending.md`](../../../.atlas/docs/en/extending.md)
