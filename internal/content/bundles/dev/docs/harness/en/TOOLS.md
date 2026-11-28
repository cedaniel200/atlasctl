# TOOLS — tools, MCP and integrations

> Everything here is optional except `atlasctl`; the OpenSpec CLI is required only when the project
> uses the `openspec` adapter. The bundle works without MCP, memory or Docker.

## Per-host setup

| Capability | OpenCode | Claude Code | Cursor | Codex |
|---|---|---|---|---|
| Instructions | `AGENTS.md` + `opencode.json` | `CLAUDE.md` → `@AGENTS.md` | `AGENTS.md` | `AGENTS.md` |
| Skills | `.agents/skills/` | `.agents/skills/` | `.agents/skills/` | `.agents/skills/` |
| Agents | `.opencode/agents/` | `.claude/agents/` | `.cursor/agents/` | No subagents |
| MCP | `opencode.json` → `mcp` | Claude configuration | Cursor configuration | Codex configuration |
| Model | Host configuration | Host configuration | Host configuration | Host configuration |

The engine (`atlasctl apply`) generates the adapters from `.atlas/agents/`. If the project uses
OpenSpec, the OpenSpec CLI generates its own command wrappers; they are not maintained by hand.

## Context7 (documentation MCP)

**What for:** verify APIs, versions and syntax before proposing or using a library.

| Host | Configuration |
|---|---|
| OpenCode | `mcp.context7` block in `opencode.json` (included in the host template) |
| Claude Code | Add the remote MCP server `https://mcp.context7.com/mcp` |
| Cursor | Add the MCP server in its configuration |
| Codex | Add the MCP server in its configuration |

**Project rule:** verify a library before using it; if you cannot, justify it in `design.md`.

⚠️ **Confidentiality:** queries go to an external service. Never include proprietary code, secrets or
personal data.

## Persistent memory

| Option | When |
|---|---|
| **Engram** | Recommended if unsure: local memory plus git sync |
| Other | Mem0, Letta or the host's native memory |
| None | The flow still works; the summary goes to the chat and the PR |

- `.engram/` is **not versioned** by default.
- If you sync across machines, decide first what is shared.
- Memory may contain sensitive context: never store secrets.

## gitleaks (secrets)

It is a **Git hook**, not an agent hook. The engine manages `.atlas/hooks/` and `core.hooksPath`;
`atlasctl doctor` reports the path state. Put a project guard in `.atlas/hooks/guards.d/`; do not
replace the generated dispatcher.

```bash
brew install gitleaks
```

The guard blocks the commit when it detects secrets. If gitleaks is not installed, the guard should
skip and report it rather than break every commit. The exact guard content is project-owned; TBD if
the project has not added it.

## Graphify (knowledge graph)

Optional and host-specific. It indexes the code and enables architecture queries.

- Not required for the flow.
- Configured as a host plugin.
- Generated artifacts are never edited by hand.

## Database MCP

Useful to inspect data during QA or analysis.

- Use **read-only** credentials.
- Point to **development data**, never production.
- Do not version the connection string: use `.env` (ignored) or the host's local configuration.

## Confidentiality

Before connecting any external tool, read [`SECURITY.md`](../../../SECURITY.md):

- What data leaves the repository.
- What is persisted.
- What is your responsibility.

## Common problems

| Symptom | Fix |
|---|---|
| Context7 does not respond | Check the network and MCP URL; the flow can continue without it. |
| Memory does not persist | Check the host configuration and that `.engram/` exists. |
| gitleaks does not run | Check `atlasctl doctor`; the project guard may be missing from `.atlas/hooks/guards.d/`. |
| Codex does not invoke a skill | Use `$name` or `/skills`; there are no subagents. |
| OpenSpec commands are missing | Use the OpenSpec CLI to generate its wrappers, if the project uses it. |
