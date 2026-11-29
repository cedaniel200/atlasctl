# Prompt standards

> Applies to every file that is **instruction**: roles, skills, project context and packs. It does not
> apply to functional or technical documentation.

---

## Rules

| Rule | Limit |
|---|---|
| One responsibility per file | If it says "and also", it is two files. |
| Length | Role ≤ 120 lines · skill ≤ 100 · project context ≤ 80 |
| Do not repeat the contract | Reference `AGENTS.md § Gates`; do not copy it. |
| Actionable and verifiable | No "be careful", "consider" or "do it well". |
| Host syntax | No `/command`, no `$command` and no host-specific fields. |
| Frontmatter | Role: prohibited; the engine generates the adapter. Skill: mandatory `name` and `description`. |
| No contradiction with the contract | If there is one, declare the conflict. |
| Language | `language.agent` for prompts; `language.user` for documentation. |

---

## How to apply the rules

### One responsibility

A role that analyzes and implements is two roles. A skill that teaches and enforces is two skills.
Split before adding sections; a longer file is not a better file.

### Length

Count the whole file, including headings and examples. If it exceeds the cap, move procedures to a
skill or reference the contract. Do not compress prose until it becomes ambiguous.

### Contract

`AGENTS.md` is the operational source. A prompt says **where** a rule lives and **when** to apply it,
not what the rule says. A copied gate drifts; a reference does not.

### Actionable

Every rule names a trigger, an action and a result. "Review the code carefully" cannot be verified;
"reject a change without a failing test first" can.

### Host syntax

The canonical role carries no YAML frontmatter, no `/command`, no `$command` and no host-specific
fields. The engine adds the adapter for each host.

The skill is the exception: its `SKILL.md` starts with YAML frontmatter and declares `name` and
`description`. That is the skill format the hosts read, not host-specific syntax.

### Conflicts

If a rule contradicts `AGENTS.md`, stop and declare the conflict in the proposal. Never silently pick
one side.

### Language

Prompts are written in `language.agent` (English by default). Documentation follows `language.user`.

---

## Approval checklist

Answer **yes** to all seven before approving a proposal:

1. Does the file have one responsibility?
2. Is it within the line cap for its type?
3. Does it reference the contract instead of copying it?
4. Is every rule actionable and verifiable?
5. Is it free of host syntax, with no role frontmatter and the required skill frontmatter?
6. Is every conflict with the contract declared?
7. Is the language correct for its type?

A **no** is a change request, not a comment.

---

## Known conflicts

- Several existing roles and skills exceed the line caps. They are reported by the guarantee check;
  their size is not a precedent.
