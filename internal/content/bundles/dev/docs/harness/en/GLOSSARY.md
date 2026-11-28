# Glossary

> Terms used in the harness documentation.

| Term | What it is |
|---|---|
| **Harness** | The content and engine that guide the agent: contract, skills, roles, profiles, hosts and checks. |
| **Content bundle** | The payload applied by `atlasctl`; this repository. |
| **Engine** | The `atlasctl` binary that resolves setup, applies content, checks and diagnoses. |
| **Core** | Shared content: `AGENTS.md`, roles, hosts, docs, packs, profiles, placeholders and skills. |
| **Host** | OpenCode, Claude Code, Cursor or Codex. |
| **Adapter** | Host-specific files generated from canonical roles and host templates. |
| **Skill** | A reusable procedure the agent loads when the task matches its description. |
| **Role / agent** | `analyst`, `engineer`, `reviewer`, `qa-analyst`, `doc-writer`; optional: `mentor`, `business-strategist`. |
| **Pack** | Optional procedural knowledge. |
| **Profile** | Stack data: commands, paths, quality and QA. |
| **Placeholder** | A closed `{{NAME}}` marker resolved from state or the profile before applying content. |
| **Base / overrides / generated / owned** | Update layers: engine-replaced, adopter-owned on a base path, regenerated, or adopter-only. |
| **State / manifest** | Engine data: project answers and the inventory of applied files with hashes and layers. |
| **Gate** | Blocking condition: approved artifact, QA, PR, archive/merge. |
