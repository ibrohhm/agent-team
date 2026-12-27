---
name: jira-create-task
description: Use when the user wants a Jira task created or an existing ticket's description rewritten in any Jira project — "create task", "make a ticket", "create task on ABC", "add flag techdebt", "update the description of ABC-1234", "give the implementation detail in the ticket". Covers finding required fields, labels, the description format, and safe description edits. Not for breaking down a ticket's scope with questions (agent-team:jira-clarify) or implementing a ticket (agent-team:dev-ticket).
---

# Jira create task

Use whichever Jira tools the session has (Atlassian MCP, a company gateway, `jira` CLI). Read each tool's schema before its first use in a session; argument names differ between them.

**Workspace rules win.** If `CLAUDE.md` names the Jira tools, a default project, required fields or field ids, use those.

## Fields

| Field | Value |
|---|---|
| Project | The one the user names, or the workspace default. Ask if neither exists |
| Issue type | `Task` unless the user names another |
| Labels | `techdebt` when the user says "techdebt" / "flag techdebt" |
| Required custom fields | Read the project's create metadata for this issue type before the first create. Ask the user which value to use when it is not obvious |

Leave assignee, sprint, priority and story points empty unless the user gives them or the project requires them. Required fields differ per project; do not reuse custom field ids from another one.

Summary: `<Verb> <what> (<repo>)`, imperative, one line.

## Description

Check which format the tool takes (plain text, markdown or ADF). Write it in soft Simplified Technical English (agent-team:write-ste): short sentences, imperative steps, exact identifiers. Three sections, in this order:

```
Background
<1-2 short paragraphs: what the task removes/changes and why. Cite the evidence (dashboard link, date).>

Implementation detail

1. <repo>
- <one change per line: file path + what to remove/change>

2. <repo>
- ...

How to test
1. <action on a named endpoint>. Make sure that <expected result>.
```

- Read the code before you write the implementation detail. Grep the route, handler, usecase, repository, mocks and tests, and the callers in related repos (gateways, frontends, API collections).
- Group implementation by repo, in deploy order (gateway route removal before the service; DB drop after the service release).
- Name exact file paths, functions and endpoints from the code you read. Do not write "and any other related code".
- Cite evidence (dashboard link, date, traffic numbers) only when the user or this session gave it. If none, write the reason the user gave and do not invent one.
- Add a "Pre-requisite" section only when the user asks for one or the change is unsafe without a confirmation (data deletion, fraud rules). Keep it short.
- If the user says "simplify", cut to the three sections above with one line per change.

## Before writing to Jira

1. Show the user the full draft (fields + description) and get a go-ahead. Creating a ticket is visible to the team.
2. To replace an existing description, first read the current raw text. Some read tools return plain text only and show inline images and smart links as blank lines; if so, use the changelog or ask the user. A description update replaces the whole field, so images and links not carried over are lost. Keep them: put the old text under an "Original notes" heading, or ask.

## After writing

- Report the key (e.g. ABC-1234) and the fields set.
- If a related note or doc tracks the work, add the ticket key there when the user asks.

## Common mistakes

| Mistake | Result | Fix |
|---|---|---|
| Required custom field not set | Create fails with a 400 | Read the create metadata first |
| `description` update over a ticket with screenshots | Images and links gone | Read the raw text first; keep old content |
| Long prerequisite and background sections | User asks to cut them | Default to the three-section format |
| Generic scope ("remove related code") | Implementer has to rediscover the call sites | List every file and call site |
