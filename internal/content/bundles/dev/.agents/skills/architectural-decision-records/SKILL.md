---
name: architectural-decision-records
description: Use when documenting, drafting, reviewing, or updating architectural decisions, ADRs, decision logs, tradeoffs, rationale, consequences, alternatives, or architecture decision history.
license: MIT
---

# Architectural Decision Records

## Overview

An ADR captures **one durable decision**, its rationale, tradeoffs and consequences, for future
readers reconstructing decision history. Project decisions live in the path declared in `AGENTS.md`
§ Document map; decisions of the change in progress live in the change's `adr.md`.

## When to use

Use when creating, reviewing or explaining an architectural decision, or when a durable decision
must be recorded. Do not use ADRs for transient implementation details, meeting notes or insignificant
decisions.

## Is it an ADR? Four questions

If **any** answer is no, it is not an ADR. Record the evaluation in `design.md`.

1. Is it **costly to reverse**?
2. Does it **cross a boundary** (module, service, team, external contract)?
3. Is there a **real alternative**?
4. Does it stay in force for **at least a year**?

If it fails, put it where it belongs:

| Not an ADR | Where it goes |
| --- | --- |
| Exact versions of libraries, SDKs or tools | Version catalog, build, lockfiles |
| Counts, metrics, hashes, «latest version» | Dated evidence in Context, never as policy |
| Tasks, deadlines, milestones, roadmap, backlog, debt | `tasks.md`, roadmap, status docs |
| Audit or ticket ids | The commit or the issue |
| Harness meta-process inside a decision | Another artifact |

Adopting, replacing or retiring a technology **is** a decision; pinning its exact version is not,
unless the ADR declares a compatibility or support policy. A version named in an accepted ADR is
**dated history, not a pin**: upgrading it needs no supersede unless the policy or technology decision
changes.

## Status, immutability and supersede

Status values: `Proposed`, `Accepted`, `Deprecated`, `Superseded`; plus optional header fields
`Confirmation` (how it was verified) and `Review` (condition or date to revisit).

An **accepted ADR is immutable**: never edit its status, body or date, and never delete it. A new
decision creates a new ADR that covers the old one:

```yaml
Supersedes: ADR-NNNN        # total
Supersedes: ADR-NNNN §N     # only section N changes
```

The current set follows the `Supersedes` links: what is not superseded stays in force; the previous
ADR remains as immutable history.

## Workflow

1. Identify the single decision; split a bundle into separate ADRs.
2. Check `preferences.md` for `preferred-style`; if unset, ask once which style to use and record it.
3. Use the matching template: `templates/madr-minimal.md`, `madr-full.md`, `nygard.md`,
   `y-statement.md` or `custom.md`.
4. Capture known facts only: context, requirements, constraints, options, rationale, consequences.
   Mark unknowns as `Unknown` or ask a focused question; never invent context or options.
5. Write honest consequences: benefits, downsides, follow-up, confirmation and review.
6. Keep history: supersede accepted ADRs (total or by section); never rewrite them away.

## Review checklist

- [ ] Single decision; passes the four questions
- [ ] Context explains why it existed and what it constrains
- [ ] Rejected options and why they lost are explicit
- [ ] Consequences include downsides and follow-up
- [ ] Status and `Supersedes` (total or `§N`) are clear
- [ ] No non-ADR content (versions as policy, tasks, metrics, ticket ids)
- [ ] Unknowns are marked, not invented

## Common mistakes

| Mistake | Fix |
| --- | --- |
| Several decisions in one ADR | Split them |
| Sales pitch without alternatives | Name rejected options and why they lost |
| Version pinned as policy | Treat it as dated history or move it to the catalog |
| Rewriting an accepted ADR | New ADR with `Supersedes`, total or `§N` |
| Omitting consequences | Write benefits, downsides and follow-up |

## Sources

adr.github.io: ADR templates and practices. See `templates/` for captured variants.
