---
name: dev-ticket
description: Use when implementing a ticketed change (Jira, GitHub issue, Linear, etc.) together with the user in any repo — from ticket fetch through branching, a confirmed plan, TDD implementation, and PR creation. Symptoms this applies to — "implement ABC-123", "start working on this ticket", "take this ticket to a PR". Not for hands-off runs by subagents (agent-team:dev-ship).
---

# dev-ticket

## Overview

End-to-end procedure for taking a ticket to an open PR. Splits into mechanical steps (script-safe) and judgment steps (must stay a live decision, never scripted).

**Repo rules win.** Read the repo's and workspace's `CLAUDE.md`/`CONTRIBUTING.md` first. Where they define the branch base, commit format, testing policy, or PR tool, follow them over the defaults here.

## When to Use

- User names a ticket (`ABC-123`, `#45`, or a URL) and wants it implemented.
- User asks to start or work on a ticket.

Not for: hands-off runs or "/dev-ship" (use `agent-team:dev-ship`), multi-repo changes, ambiguous/ill-defined scope (clarify first), or work with no ticket (skip step 1).

## Steps

1. **Fetch the ticket.** Use the tracker tool available for it (Jira MCP, `gh issue view`, etc.). Read the linked RFC/design doc if one exists — don't assume scope from the summary alone.
2. **Branch.** Update the repo's default branch, then `git checkout -b <type>/<TICKET>_<short-desc>` per repo convention.
3. **Explore.** Read the existing code the ticket touches — callers, existing patterns, duplication. Note anything the ticket's stated approach conflicts with (e.g. an existing capability the ticket claims doesn't exist).
4. **Design decision — judgment, not scriptable.** Where does new logic live? Which existing module owns it? Ask the user when more than one reasonable answer exists. Do not default to "wherever's easiest to wire" — architecture mistakes here are expensive to unwind later.
5. **Plan and confirm before touching code.** Write the plan in this format — one `Task N` block per planned commit, each self-contained with its own verify-then-commit checklist — then get explicit go-ahead. Skipping this step is the single most common rework cause — a plan surfaces scope disagreements before code exists to discard.

   ```
   Plan for <TICKET>: <goal>

   *Branch:* `<type>/<TICKET>_<short-desc>`

   ---

   *Context*
   <why this change, what existing capability/interface it hooks into>

   ---

   *Task 1 — <name>*
   *Files:*
   • Create: <path>
   • Modify: <path>

   • [ ] <concrete step, e.g. write failing test for X>
   • [ ] <concrete step, e.g. implement X>
   • [ ] Verify: <e.g. build clean, test passes>
   • [ ] Commit: `<type>(<scope>): <subject>` (plus ticket/tags if the repo requires them)

   ---

   *Task 2 — <name>*
   ...
   ```

   Each task's checklist is where TDD (step 7) and the commit format (step 6) actually get executed — the plan is the contract, the later steps are just "do what task N says." State the branch name here even if step 2 already created it — the user confirms the name alongside the rest of the plan, not buried in an earlier mechanical step.
6. **Commit format lookup.** Check what the repo expects in a commit subject before the first commit: its docs, recent `git log` on the default branch, and any CI config that reads tags from commit messages. Use the `agent-team:dev-commit` skill for anything the repo doesn't define. **Bake required tickets or tags into commit messages from the start** (see Common Mistakes).
7. **TDD per Task N.** RED (write failing test, verify it fails for the right reason) → GREEN (minimal code) → verify → commit, following that task's checklist from step 5. One commit per Task N block.
8. **Full test gate.** Run the repo's real test command (from its docs, Makefile, package scripts, or CI config) before push — not just the touched package.
9. **Push.** `git push -u origin <branch>`.
10. **Create the PR.** Use the PR skill or tool for the repo's host (a workspace PR skill if one is loaded, `gh pr create` for GitHub). Target the repo's default branch unless told otherwise, and show the title and description draft before creating.

## Common Mistakes

| Mistake | Fix |
|---|---|
| Committing without a tag CI needs, adding it after push | Settle the format in step 6, before the first commit. Retrofitting means amend + force-push — extra risk for no reason. |
| Jumping from design straight to code | Do step 5 (plan + confirm) every time, even for "obviously right" designs. |
| Copying commit tags from another repo's convention | The repo's own docs, history and CI config are the source of truth; check before assuming. |
| Scripting the architecture decision (step 4) | Don't. Read the actual code and ask the user when ambiguous — this is exactly where an over-eager skill produces confidently wrong output. |

## Related

- `agent-team:dev-commit` — default commit, branch and PR body format.
- `agent-team:dev-ship` — autonomous version of this flow, run by subagents. Use this skill when the user wants to stay in the loop.
- `agent-team:memory` — save non-obvious architecture decisions from step 4 so future tickets in the same domain don't re-litigate them.
