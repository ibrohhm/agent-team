---
name: dev-incident-report
description: Use when a production incident, error spike or data or money mismatch must be written up — user says "incident report", "incident summary", "write the RCA", "postmortem", "document this incident", or has finished an investigation and wants a doc to share with the team. Not for finding the cause, and not for risks of a planned change (agent-team:dev-prod-risk).
---

# Incident report

**Workspace rules win.** If `CLAUDE.md` names a report format, timezone, severity scale or tools, use those.

A markdown report another engineer can act on without asking the author. Every claim traces to a log line, a metric, a `file:line`, or a person who said it.

## Before writing

1. Collect the evidence: log exports, metric query, code, ticket and PR. If nobody has looked for the cause yet, do that first, with a debugging skill if one is available. If it is partly known, write the report and mark the unproven steps as inferred.
2. Recount every number from the raw export. One failure often writes several log lines, so count one `caller` line per attempt. Record the export's limits: row cap, time range, filters.
3. Convert all times to one timezone: the one the workspace rules name, else the user's local one. Log tools often export in UTC, so compare the export's timestamp with the one inside the log line.
4. Read the code at the deployed version (for example the image tag in the log metadata) and take `file:line` from there. With several tags, use the newest and check that the older ones have the same logic. If a service's version is not in the logs, say which version you read.
5. Scan the same export for other error types. A different problem gets one line under Open questions. If money moved or a record is wrong, also give it an action item and tell the user first.

## Template

Keep all sections, in this order. Write `None found` when a section is empty.

````markdown
# Incident Summary: <what went wrong> (<short cause>)

**Date of incident:** <first occurrence, or the measured range> <timezone>
**Service:** <repo> (`<deployment>`, `<deployment>`)
**Status:** <Open | Mitigated | Resolved>, <what is pending>
**Severity:** <value or [sev?]>
**Author:** <the user; git user.name if not stated>
**Last updated:** <D Mon YYYY>

---

## 1. Executive summary

<Paragraph 1: what happened, to whom, how much.>

<Paragraph 2: the resulting state, and what the system did about it.>

<Paragraph 3: the root cause in plain words, and when it can happen again.>

## 2. Impact

| Item | Value |
|---|---|
| Customers / records affected | <confirmed count>. <what is not counted yet> |
| Amount | <value and currency, and whether money moved. Drop this row if no money is involved> |
| <one row per identifier: account, order id, reference, correlation-id> | `<value>` |
| Customer risk | <overpayment, delay, none> |

## 3. Timeline (<timezone>)

| Time | Event |
|---|---|
| <HH:MM:SS.mmm> | <who did what, endpoint or topic, result> |

## 4. Root cause

<One sentence.>

1. <One step of the failure per line, each with `repo/path/file.go:line`.>

## 5. Contributing factors

- <Condition that made it likelier, bigger, or harder to detect.>

## 6. Code flow

```plantuml
@startuml
autonumber
<participants, then the failing path with real times>
@enduml
```

## 7. Action items

| # | Action | Owner | Due |
|---|---|---|---|
| 1 | <verb + object + how to verify> | <name or [owner?]> | <date or [date?]> |

## 8. Open questions

- <What is unknown, and what would answer it.>

## 9. Lessons

- <A rule that applies beyond this incident.>

## Data sources

- <Export file name, line count, range, cap> · <metric query> · <code version> · <ticket / PR>
````

## Filling it in

- **Unknown values** stay as visible placeholders: `[sev?]`, `[owner?]`, `[date?]`. List them to the user at the end.
- **Inferred steps** carry the word "inferred" plus what would confirm them, and get an action item.
- **Header lines** end with two spaces so markdown keeps the line breaks.
- **Customers** are identified by account or record ID. Leave names, phone numbers and national ID numbers out.
- **Timeline** bolds the row where it went wrong. For a repeating error, trace one representative record from first to last event, and put the totals in Impact.
- **Action items** order: fix affected customers, ship a fix that is already in a PR (with ticket and PR links), confirm the cause, count other cases, alert, prevent.
- **Style**: short sentences, exact identifiers in backticks, no blame on people.

## Deliver

1. Save as `incident-summary_<short-name>_<DD-mon-YYYY>.md` in the folder the user names, or the scratchpad.
2. Give the user the path, the open placeholders, and every inferred claim.
3. Share it (chat, wiki, ticket) only after the user names the destination and approves the text. Use the tools the workspace rules name.
