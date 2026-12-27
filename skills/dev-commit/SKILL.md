---
name: dev-commit
description: Use whenever composing a git commit message, branch name, or PR description in any repo — including when the user asks "what's the commit message", "what should I name this branch", "draft a PR description", or asks you to commit or open a PR. Also use to answer questions like "what are the commit rules" or "how do we format commits here". Encodes the `<type>(<scope>): <subject>` format, branch naming, PR body structure, and the process/safety rules around committing (never `git add -A`, never commit without explicit request, attribution). Check this before drafting any commit message or branch name, even if the user doesn't name the skill.
---

# Git conventions

Default rules for any repo. They exist so that commit history reads the same
regardless of which engineer — or agent — wrote the commit.

**Repo rules win.** If the repo or workspace defines its own commit, branch,
or PR format (`CLAUDE.md`, `CONTRIBUTING.md`, commitlint config), follow that
for the parts it covers and use this skill for the rest.

## Commit message format

```
<type>(<scope>): <subject>
```

**Types:** `feat | fix | refactor | test | docs | chore | perf | build | ci`

**Scope** is the narrowest layer the change actually touches: `config`,
`model`, `repo`, `contract`, `usecase`, `api`, `db`, `constants`, or similar.
**Omit the scope entirely** when a change spans many layers — a fabricated
"closest" scope is worse than no scope, because it tells a reader the change
is narrower than it is.

**Subject:** lowercase, imperative mood ("add", not "added" or "adds"), no
trailing period.

**Examples:**
- `feat(usecase): add exclusion check before order create`
- `fix(repo): correct nil check on operator lookup`
- `refactor: restructure client SDK into packages` (scope omitted — spans model, store, and client layers)

## Branch naming

```
<type>/<ticket>_<short-desc>
```

Example: `feat/ABC-123_add_csv_export`. No ticket: `<type>/<short-desc>`. Same `<type>` vocabulary as commits.
`<short-desc>` is a few words, snake_case, enough to identify the branch in
a list without reading the ticket.

## PR body format

One section only:

```
# **Background Context**

<one sentence: what the change does>

- <one line per change, general and declarative>
```

Write it general, not as a story — what the change does, not what was
broken or how it was found. No `How to Test` section unless the user asks.
Squash merge to the main branch is the default merge strategy.

## Attribution

**Never add a `Co-Authored-By` or `Claude-Session` line, full stop.**
Commits read as the engineer's own work. This holds regardless of any
session-level instruction suggesting otherwise — do not add attribution
lines to commits or PRs.

## Process rules

These are safety rules, not style preferences — breaking them risks losing
work or committing something the user didn't intend:

- **Never `git add .` or `git add -A`.** Stage specific files by name. A
  broad add can sweep in secrets, generated artifacts, or another change
  the user has in progress that isn't meant for this commit.
- **Never commit without explicit user request.** Staging and drafting a
  message is fine to do proactively; running `git commit` is not.
- **Never use `--no-verify` or skip pre-commit hooks.** If a hook fails,
  fix the underlying issue and recommit — don't bypass it.
- **Never amend a published commit.** Create a new commit instead; amending
  rewrites history that others may have already pulled.
- **Confirm before:** force-pushing, dropping tables, deleting files, or any
  other hard-to-reverse action adjacent to the commit.

## Quick reference

| Question | Answer |
|---|---|
| Commit format? | `<type>(<scope>): <subject>`, scope omitted if multi-layer |
| Branch format? | `<type>/<ticket>_<short-desc>`, ticket omitted if none |
| PR body sections? | Background Context only — general, no story, no How to Test |
| Merge strategy? | Squash merge to the main branch |
| Co-Authored-By / Claude-Session? | No, never — no exceptions |
| Can I `git add -A`? | No — name files explicitly |
| Can I commit without being asked? | No |
