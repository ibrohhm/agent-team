# agent-team

General-purpose skills and agents for Claude Code: take a ticket to a PR, clarify Jira tickets, design a product, review and clean up code, and remember project facts. Works in any repo.

## Skills

Names start with their group. Type `/agent-team:` in Claude Code to see them all.

| Skill | What it does |
|---|---|
| **dev** | |
| `dev-ship` | Hands-off: subagents clarify, plan, implement, review and test on a branch |
| `dev-ticket` | Together with you: ticket → confirmed plan → code → PR |
| `dev-commit` | Rules for branch names, commit messages and PR descriptions |
| `dev-prod-risk` | Worst-case risks and a checklist before a production activity |
| `dev-incident-report` | Writes up a production incident: impact, timeline, root cause, diagram, action items |
| **jira** | |
| `jira-clarify` | Asks scope questions, then writes the implementation detail |
| `jira-create-task` | Creates a task or rewrites its description |
| **product** | |
| `product-design` | App idea → PRD and UX doc |
| `product-tech-spec` | PRD and UX doc → technical spec |
| `product-ui-spec` | UX doc → full page content per screen |
| `product-backlog` | PRD, UX doc and tech spec → epics and stories |
| `product-android-homepage` | Landing page with a direct APK download, on Cloudflare |
| **code** | |
| `code-endpoint-diagram` | PlantUML sequence diagram for one endpoint |
| `code-remove-dead-go` | Proves Go code is unused, then removes it |
| `code-review-side-effects` | Reviews changes that create resources in another service |
| `code-test-score` | Scores a Go repo's unit tests from 0 to 100 in the terminal, with what to fix first |
| `code-wiremock-setup` | WireMock stubs to run a service locally with mocked upstreams |
| **write** | |
| `write-ste` | Rewrites text in Simplified Technical English |
| **learn** | |
| `learn-topic` | Teaches a new topic: core concepts, how they connect, quiz, small task |
| **no group** | |
| `bro` | Restates the last message in plain language |
| `memory` | Saves and recalls project facts |

Commands below are shortened. The full name has the plugin prefix, e.g. `/agent-team:dev-ship`. Plain `/ship` is a different, built-in Claude Code command.

## `dev-ship` pipeline

```
/dev-ship <jira key or task description>
       │
       ▼
  [clarifier]     shallow codebase scan, confirms scope or asks one question
       │
       ▼
  [planner]       explores codebase, writes implementation plan
       │
       ▼
  [implementer]   executes plan task-by-task, commits each chunk
       │
       ▼
  [reviewer]      diffs branch vs base, flags Blockers and Nits
       │    ▲
       │    │ if blocked (max 2 attempts)
       ▼    │
  [implementer]   fixes blockers from reviewer feedback
       │
       ▼
  [tester]        runs the repo's own test + lint commands
       │
       ▼
  branch ready for human review
```

Each stage gates the next. A Blocker or test failure stops the pipeline and preserves the branch for manual pickup. Reviewer blockers trigger one automatic retry before stopping.

## Memory setup

The `agent-memory` MCP server (declared in `.mcp.json`) needs its vault directory to exist before it starts. One time:

```bash
mkdir -p ~/agent-memory/{services,flows,rules,global}
```

Restart Claude Code afterwards so the server boots. Service subfolders are created as facts arrive.

## Memory

Project and domain knowledge persists in an Obsidian vault at `~/agent-memory`. No slash command — plain language triggers it.

Save:

```
remember that payment vendor callbacks retry 3x then stop
don't forget the ledger only posts after settlement
```

Recall:

```
what do I know about vendor callbacks
did we decide anything about ledger posting
```

Facts are filed by subject: `services/<repo-name>/` for anything one service, app or repo owns, plus `flows/`, `rules/`, and `global/`. A new fact that contradicts a stored one replaces it and leaves a `**Superseded:**` line behind.

### Save on session close

A `SessionEnd` hook (`hooks/save-memory.sh`) checks every interactive session when it closes. It starts a background `claude -p` run that resumes a copy of the session and saves its durable facts with the `memory` skill. If nothing qualifies, it saves nothing.

- Uses tokens on every close. The run uses sonnet and re-reads the whole session.
- Results go to `~/.claude/save-memory.log`.
- Skipped for one-shot `claude -p` runs, and when `~/agent-memory` does not exist.

## Recommended workflow

```
/jira-clarify ABC-123        ← clarifies scope, writes impl detail to Jira
/dev-ship ABC-123            ← fetches enriched Jira description, ships it
```

Or with plain text:

```
/dev-ship fix payment retry logic for refunds
```

## Main skills in detail

### `/dev-ship` — full pipeline

Accepts a Jira key or free-text description:

```
/dev-ship ABC-123
/dev-ship fix payment retry logic
```

**Jira mode** (`ABC-123`): fetches ticket description as task context. If you ran `/jira-clarify` first and updated the Jira description, that impl detail is passed directly to the planner — no redundant exploration.

**Text mode**: clarifier does a shallow codebase scan and may ask one scoped question before proceeding.

Branch names follow `dev-commit`: `<type>/<ticket>_<short-desc>`. The type is inferred from task keywords (`fix`, `refactor`, `test`, `chore`, default `feat`).

Success output:

```
Branch: fix/ABC-123_payment_retry

[clarifier]   ✓ CLEAR
[planner]     ✓ Plan written → docs/superpowers/plans/2026-06-10-ABC-123_payment_retry.md
[implementer] ✓ 3 commits on fix/ABC-123_payment_retry
[reviewer]    ✓ No blockers. 1 nit(s)
[tester]      ✓ PASS

Branch ready for human review.
```

With review retry:

```
[implementer] ✓ (initial) + ✓ (retry 1)
[reviewer]    ✓ (passed on attempt 2). 0 nit(s)
```

**Safety checks before branch creation:**
- Uncommitted changes → stop
- Branch already exists + plan found → resume from implementer
- Branch already exists + no plan → stop with instructions

### `/jira-clarify` — Jira ticket breakdown

```
/jira-clarify ABC-123
/jira-clarify https://<site>.atlassian.net/browse/ABC-123
```

Fetches the ticket with whatever Jira tools the session has, then runs two stages:

**Stage 1 — clarifier:** shallow codebase scan, asks targeted questions about deliverable, done criteria, input/trigger, scale, and side effects.

**Stage 2 — breakdown:** deep codebase exploration with confirmed scope, identifies reuse candidates and integration points, writes concise implementation detail:

```
**Background**
<1-2 sentences>

**Approach**
<component type + pattern>

**Steps**
1. ...

**Key reuse**
- internal/handler/payment.go:42 — existing retry wrapper
```

Offers to update the Jira description with the result. Once updated, `/dev-ship ABC-123` picks it up directly.

### `/product-design` — product design pipeline

```
/product-design cashier app for small warung
```

Asks questions as a product manager, then as a UX designer. Produces:
- `<app-name>-prd.md` — Product Requirements Document
- `<app-name>-ux.md` — UX Design Document

Then run `/product-tech-spec`, `/product-ui-spec` and `/product-backlog` in the same folder. Each one picks up the files written before it.

## Agents

Named after the skill that uses them. The other skills run in the main session.

| Agent | Model | Role |
|-------|-------|------|
| `dev-ship-clarifier` | sonnet | Shallow scan to confirm scope or ask one targeted question |
| `dev-ship-planner` | sonnet | Explores codebase, writes a bite-sized plan in plain steps, no code |
| `dev-ship-implementer` | sonnet | Executes plan step-by-step, commits each task; fixes reviewer blockers on retry |
| `dev-ship-reviewer` | sonnet | Diffs branch vs base, flags Blockers (correctness, security, idempotency, timeouts, inconsistent state) and Nits |
| `dev-ship-tester` | haiku | Runs the repo's own test and lint commands; reports SKIPPED when there are none |
| `jira-clarify-scope` | sonnet | Reads ticket content, shallow scan, asks clarification questions |
| `jira-clarify-breakdown` | sonnet | Deep codebase exploration, writes implementation detail |

## Installation

```
/plugin marketplace add ibrohhm/agent-team
/plugin install agent-team
```

Or install locally:

```bash
git clone https://github.com/ibrohhm/agent-team
/plugin marketplace add ./agent-team
/plugin install agent-team
```

## Requirements

- Claude Code with plugin support
- Any Jira tool, e.g. Atlassian MCP (for `/jira-clarify` and `/dev-ship ABC-123`)
- The repo's own toolchain (for tester agent)
- Node.js with `npx` (for the `agent-memory` MCP server)
- `jq` (for the session-close memory hook)
