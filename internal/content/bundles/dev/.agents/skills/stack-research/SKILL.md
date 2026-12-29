---
name: stack-research
description: Use when proposing a stack profile or verifying a profile value — carries the closed question list and the evidence rule. Trigger: "research this stack", "propose a stack profile", "what are the real commands?".
---

# Stack research

> Use when a project needs a stack profile, or when a profile value is unverified. The result is a
> **profile proposal**, never an applied profile.

---

## Before you start

- Read the project context and the detector output.
- Do not assume a framework or a version; ask or mark `TBD`.
- The harness makes no network requests. Name the source to consult; the human runs it.

---

## Closed questions

Answer all of them. Each answer is a fact with a source, or `TBD`.

1. **Language, runtime and version.** What runs, which version, and where is it declared?
2. **Package manager and commands.** Which manager, and the real install, build, run, test, lint and
   quality commands?
3. **Tests and strategy.** Which framework, and what does "tested" mean here: unit, integration, e2e?
4. **Style, format and static analysis.** Which tools, which config and which gate?
5. **Layers and dependency rules.** Which layers exist, which direction dependencies point, and which
   SOLID/pattern decisions are actually applied?
6. **Conventions.** Naming, errors and logging: what is the project rule?
7. **Known risks.** Which stack limits or pitfalls affect the design?

---

## Evidence rule

| State | Meaning |
|---|---|
| **sourced** | official documentation for the version in use, or a reproducible experiment in the project |
| **TBD** | no source yet; say what would confirm it |

No "best practices" without a source. No blog or model memory as the only source.

---

## Output

Return a **profile proposal** in the `profile.yaml` shape:

- `stack`, `structure` and `commands`;
- `quality` and `qa` when known;
- `notes` with the sources and the explicit `TBD` list.

Do not write `.atlas/profiles/<id>.yaml`; the human or `profile detect` applies it.

---

## Review

Before approval, check the proposal against `prompt-standards`:

- single responsibility;
- line cap for its type;
- contract referenced, not copied;
- actionable rules;
- no host syntax or frontmatter;
- declared conflicts;
- correct language.

---

## Do not

- Invent commands, versions or frameworks.
- Present a proposal as an applied profile.
- Make network requests from the harness.
- Copy generic advice without a source.
