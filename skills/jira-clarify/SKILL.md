---
name: jira-clarify
description: Two-stage pipeline for Jira ticket breakdown. Fetches the ticket, then stage 1 (jira-clarify-scope): shallow codebase scan, asks clarification questions. Stage 2 (jira-clarify-breakdown): deep codebase exploration with confirmed scope, writes concise implementation detail. Triggers on "/jira-clarify <JIRA_KEY or URL>".
---

# /jira-clarify

Two-stage pipeline: clarify scope first, then break down implementation.

## Steps

### 1. Derive variables

```bash
pwd
```

From ARGUMENTS:
- If it's a full URL (contains `/browse/`), extract the key after `/browse/`, without any query string
- Otherwise use ARGUMENTS as-is as the Jira key

Set:
- `WORKDIR` = output of `pwd`
- `JIRA_KEY` = extracted key (e.g. `ABC-123`)

### 2. Fetch the ticket

Use the Jira tools this session has (Atlassian MCP, a company gateway, `jira` CLI). If `CLAUDE.md` names which one, use that. If the tool needs a site or `cloudId`, take it from the URL in ARGUMENTS, or list the accessible sites and ask when there is more than one.

Set `TICKET` = summary + full description, as text.

If the ticket cannot be read, print:
```
[jira-clarify] ✗ FETCH FAILED
Reason: <error>
```
Stop.

### 3. Dispatch jira-clarify-scope agent

Dispatch subagent `agent-team:jira-clarify-scope` with:
```
JIRA_KEY: <JIRA_KEY>
TICKET: <TICKET>
WORKDIR: <WORKDIR>
```

### 4. Handle clarifier output

**If output contains `CLARIFY:`**

Extract the questions after `CLARIFY:`.

Use AskUserQuestion to ask the user those questions (combine into 1–4 questions max).

Once answered, build `CONTEXT`:
```
Q: <question>
A: <user answer>
... (one block per question)
```

**If output contains `FAIL:`**

Print:
```
[jira-clarify] ✗ CLARIFY FAILED
Reason: <everything after "FAIL: ">
```
Stop.

### 5. Dispatch jira-clarify-breakdown agent

Dispatch subagent `agent-team:jira-clarify-breakdown` with:
```
JIRA_KEY: <JIRA_KEY>
TICKET: <TICKET>
WORKDIR: <WORKDIR>
CONTEXT: <CONTEXT>
```

### 6. Handle breakdown output

**If output contains `IMPL_DETAIL:`**

1. Extract full content after `IMPL_DETAIL:` as `IMPL_CONTENT`
2. Print:
```
[jira-clarify] ✓ <JIRA_KEY>
```
Then print IMPL_CONTENT as-is.
3. Ask user: "Update Jira description with this result?"
   - If yes: update the description of `JIRA_KEY` to IMPL_CONTENT with the same Jira tools. This replaces the whole field, so if the old description has images or links, say so and ask before overwriting. Print `[jira-clarify] description updated`.
   - If no: do nothing.

---

**If output contains `CLARIFY:`**

Extract the questions after `CLARIFY:`.

Use AskUserQuestion to ask the user those questions (combine into 1–4 questions max).

Once answered, append answers to `CONTEXT` and re-dispatch breakdown (Step 5).

Repeat until `IMPL_DETAIL:` or `FAIL:` is returned.

---

**If output contains `FAIL:`**

Print:
```
[jira-clarify] ✗ BREAKDOWN FAILED
Reason: <everything after "FAIL: ">
```
