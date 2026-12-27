---
name: dev-ship
description: Orchestrates a clarifier → planner → implementer → reviewer → tester pipeline. Accepts a Jira key (ABC-123) or free-text. Clarifies scope, creates a branch, plans, implements, reviews, and tests — all before human touch. Triggers on "/dev-ship <task or jira key>".
---

# /dev-ship

Run the full autonomous ship pipeline from a Jira key or free-text task description.

## Steps

### 0. Detect mode and clarify task scope

```bash
pwd
```

**Detect input mode from ARGUMENTS:**
- If ARGUMENTS matches pattern `[A-Z]+-[0-9]+` (e.g. `ABC-123`) → **Jira mode**:
  - Set `JIRA_KEY = ARGUMENTS`
  - Fetch the ticket with the Jira tools this session has (Atlassian MCP, a company gateway, `jira` CLI). If `CLAUDE.md` names which one, use that. If the tool needs a site or `cloudId`, list the accessible sites and ask when there is more than one.
  - If the ticket cannot be read → **stop** and report the error. Nothing has been created yet.
  - Set `TASK_CONTEXT = <ticket summary>\n<ticket description>`
- Otherwise → **Text mode**:
  - Set `JIRA_KEY = ""`
  - Set `TASK_CONTEXT = ARGUMENTS`

Dispatch subagent `agent-team:dev-ship-clarifier` with:
```
TASK_CONTEXT: <TASK_CONTEXT>
WORKDIR: <output of pwd>
```

Check return:
- Contains `CLEAR` and `RESUME:` → extract the RESUME text, proceed to step 0.5
- Contains `CLARIFY:` → ask user with AskUserQuestion using the question after `CLARIFY:`, append answer to TASK_CONTEXT: `<TASK_CONTEXT>\nClarification: <answer>`. Dispatch `agent-team:dev-ship-clarifier` again (round 2) with the enriched TASK_CONTEXT.
  - Round 2 contains `CLEAR` and `RESUME:` → extract the RESUME text, proceed to step 0.5
  - Round 2 still contains `CLARIFY:` → **stop**. Nothing has been created yet (no branch, no plan). Report:
    ```
    [clarifier] ✗ Still ambiguous after 2 rounds
    Question: <everything after "CLARIFY: ">

    Re-run /dev-ship with more context.
    ```

### 0.5. Resume gate

Ask the user via AskUserQuestion:
```
<RESUME>

Proceed to plan?
```
Single option: "Yes, proceed". Free-text feedback comes through the tool's built-in "Other" input — no extra option needed for it.

- "Yes, proceed" selected → continue to step 1 with current TASK_CONTEXT.
- Free-text feedback given (attempt 1 of 2) → append `Resume Feedback: <feedback>` to TASK_CONTEXT, dispatch `agent-team:dev-ship-clarifier` again with the enriched TASK_CONTEXT, extract the new RESUME, show the gate again.
- Free-text feedback given again (attempt 2 of 2) → **stop**. Nothing has been created yet (no branch, no plan). Report:
  ```
  [clarifier] ✗ Resume rejected after 2 attempts

  Re-run /dev-ship with more context.
  ```

### 1. Derive slug, infer type, and create branch

Branch names follow the `agent-team:dev-commit` skill, unless the repo or workspace `CLAUDE.md` defines its own format.

**Derive slug:**
- `short_desc` = 2-5 words that name the change, from the ticket summary or TASK_CONTEXT, in lowercase snake_case, max 40 characters
- Jira mode (`JIRA_KEY` is set): `slug = <JIRA_KEY>_<short_desc>`, key in uppercase — e.g. `ABC-123_parent_product_audit`
- Text mode: `slug = <short_desc>` — e.g. `"Add payment retry logic for refunds"` → `refund_payment_retry`

Infer TYPE from TASK_CONTEXT (first match wins, case-insensitive):
- Contains "fix", "bug", "repair", "resolve", "broken", "crash" → `TYPE=fix`
- Contains "refactor", "cleanup", "clean up", "restructure" → `TYPE=refactor`
- Contains "test", "spec", "coverage" → `TYPE=test`
- Contains "chore", "bump", "upgrade", "update dep" → `TYPE=chore`
- Default → `TYPE=feat`

Get today's date:
```bash
date +%Y-%m-%d
```

Set these variables (used in subsequent steps):
- `BRANCH` = `<type>/<slug>`
- `PLAN_PATH` = `<repo-root>/docs/superpowers/plans/<date>-<slug>.md`
- `WORKDIR` = output of `pwd`
- `START_BRANCH` = output of `git branch --show-current`, before creating the new branch

Check for uncommitted changes:
```bash
git status --porcelain
```
If output is non-empty → **stop**:
```
Cannot start: working tree has uncommitted changes. Commit or stash first.
```

Check if branch already exists. In Jira mode match on the key, since `short_desc` can differ between runs:
```bash
git branch --list '*/<JIRA_KEY>_*'   # Jira mode
git branch --list '<type>/<slug>'    # Text mode
```
If more than one matches → ask the user which one to resume.
If one matches:
- Set BRANCH to that branch
- Look for existing plan (use `<slug>` instead of `<JIRA_KEY>_` in text mode):
  ```bash
  ls <repo-root>/docs/superpowers/plans/*-<JIRA_KEY>_*.md 2>/dev/null | tail -1
  ```
- If plan file found → set PLAN_PATH to that file, run `git checkout <BRANCH>`, print `Resuming: branch <BRANCH>, plan <PLAN_PATH>`, **skip to step 3**
- If no plan file → **stop**:
  ```
  Branch <BRANCH> exists but no plan found. Delete the branch or add a plan file to resume.
  ```

Create branch:
```bash
git checkout -b <type>/<slug>
```

Create the plan directory if it does not exist:
```bash
mkdir -p <repo-root>/docs/superpowers/plans
```

### 2. Run planner

Dispatch subagent `agent-team:dev-ship-planner` with this exact message body:
```
TASK: <TASK_CONTEXT>
PLAN_PATH: <PLAN_PATH>
WORKDIR: <WORKDIR>
JIRA_KEY: <JIRA_KEY>
```
(omit `JIRA_KEY` line if empty)

Check the agent's return message:
- If it contains `PLAN_WRITTEN:` → extract the path and continue to step 2.5
- If it contains `AMBIGUOUS:` → run `git checkout <START_BRANCH> && git branch -D <BRANCH>`, then **stop**:
  ```
  [planner] ✗ AMBIGUOUS
  Question: <everything after "AMBIGUOUS: ">

  Branch deleted. Clarify and re-run /dev-ship.
  ```
- If it contains `FAIL:` → run `git checkout <START_BRANCH> && git branch -D <BRANCH>`, then **stop**:
  ```
  [planner] ✗ FAILED
  Reason: <everything after "FAIL: ">

  Branch deleted.
  ```

### 2.5. General-plan gate

Read PLAN_PATH and extract only the `**Goal:**`, `**Architecture:**`, and `**Tech Stack:**` lines from the plan header — no task titles, no steps, no code.

Ask the user via AskUserQuestion:
```
**Goal:** <extracted>
**Architecture:** <extracted>
**Tech Stack:** <extracted>

Proceed to implementer?
```
Single option: "Yes, proceed". Free-text feedback comes through the tool's built-in "Other" input.

- "Yes, proceed" selected → continue to step 3.
- Free-text feedback given (attempt 1 of 2) → append `Plan Revision Feedback: <feedback>` to TASK, re-dispatch `agent-team:dev-ship-planner` with the same PLAN_PATH (this overwrites the plan file) and the enriched TASK, extract the new header fields, show the gate again.
- Free-text feedback given again (attempt 2 of 2) → **stop**. Branch and plan file are preserved (not deleted). Report:
  ```
  [clarifier]   ✓
  [planner]     ✗ Plan rejected after 2 attempts

  Branch <BRANCH> and plan <PLAN_PATH> preserved. Manual plan revision required.
  ```

### 3. Run implementer (initial)

Dispatch subagent `agent-team:dev-ship-implementer` with:
```
PLAN_PATH: <PLAN_PATH>
BRANCH: <BRANCH>
```

Check return:
- Contains `DONE:` → store commit info as `initial_commit_info`, proceed to step 4
- Contains `FAIL:` → **stop**. Report:
  ```
  [planner]     ✓
  [implementer] ✗ FAILED
  Reason: <everything after "FAIL: ">

  Branch <BRANCH> preserved with partial commits. Pick up from implementer.
  ```

### 4. Review-retry loop

Set `review_attempt = 1`, `max_attempts = 2`.

Track implementer results: start with list `["initial"]`.

**Loop:**

Dispatch subagent `agent-team:dev-ship-reviewer` with:
```
BRANCH: <BRANCH>
```

**If `REVIEW_RESULT: PASS`** → continue to step 5.

**If `REVIEW_RESULT: BLOCKED`:**

- If `review_attempt >= max_attempts` → **stop**. Report:
  ```
  [planner]     ✓
  [implementer] <implementer attempts summary>
  [reviewer]    ✗ BLOCKED after <review_attempt> attempt(s)

  <full reviewer output>

  Branch <BRANCH> preserved. Manual review required.
  ```
  Where `<implementer attempts summary>` is:
  - No retries yet: `✓ (initial)`
  - After one retry: `✓ (initial) + ✓ (retry 1)`

- Otherwise:
  - Extract blocker lines: take all lines starting with `- ` that appear after `BLOCKERS:` and before `NITS:` (or end of output) in the reviewer output
  - Dispatch subagent `agent-team:dev-ship-implementer` with:
    ```
    PLAN_PATH: <PLAN_PATH>
    BRANCH: <BRANCH>
    REVIEW_BLOCKERS:
    <paste BLOCKERS lines from reviewer output, one per line>
    ```
  - Check return:
    - Contains `DONE:` → append `"retry <review_attempt>"` to attempts list, increment `review_attempt`, **continue loop**
    - Contains `FAIL:` → **stop**. Report:
      ```
      [planner]     ✓
      [implementer] ✓ (initial) + ✗ FAILED (retry <review_attempt>)
      Reason: <everything after "FAIL: ">

      Branch <BRANCH> preserved with partial commits. Fix manually.
      ```

### 5. Run tester

Dispatch subagent `agent-team:dev-ship-tester` with:
```
WORKDIR: <WORKDIR>
```

Check return:
- Contains `TEST_RESULT: PASS` → continue to step 6
- Contains `TEST_RESULT: SKIPPED` → continue to step 6, and show the reason in the summary. Never report it as a pass.
- Contains `TEST_RESULT: FAIL` → **stop**. Report:
  ```
  [planner]     ✓
  [implementer] ✓
  [reviewer]    ✓
  [tester]      ✗ FAILED

  <full tester output>

  Branch <BRANCH> preserved. Fix failing tests.
  ```

### 6. Print success summary

Build the implementer label from the attempts list:
- No retries (`["initial"]`): `✓ <initial_commit_info>`
- One retry (`["initial", "retry 1"]`): `✓ (initial) + ✓ (retry 1)`

Build the reviewer label:
- Passed on attempt 1: `✓ No blockers. <nit count> nit(s)`
- Passed after retry: `✓ (passed on attempt 2). <nit count> nit(s)`

Build the tester label:
- Passed: `✓ PASS`
- Skipped: `– SKIPPED: <reason>`

```
Branch: <BRANCH>

[planner]     ✓ Plan written → <PLAN_PATH>
[implementer] <implementer label>
[reviewer]    <reviewer label>
[tester]      <tester label>

<nits section from reviewer output, if any>

Branch ready for human review.
```
