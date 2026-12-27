---
name: code-review-side-effects
description: Use when reviewing or critiquing a backend change where a cronjob, message consumer, or handler calls another service that creates durable resources (accounts, wallets, subscriptions, ledger entries) — e.g. "create X in the customer service after commit", a retry sweep over a status column, a new entity status, or an SDK bump to reach a new field. Also use when asked to "critique as a senior engineer" or "review before merge" on such a branch.
---

# Reviewing cross-service side effects

## Core principle

A change that makes another service create real resources fails in ways a
diff-level read misses: the resources nobody reads, the retry that never
ends, the "success" that wasn't. Reviewers reliably catch the mechanics
(timeouts, unordered queries, unconditional updates). They reliably miss
the questions below, because answering them means leaving the diff.

## The review contract

Your review MUST contain one answer per row of this table, each backed by a
file:line, a command output, or "unknown — ask <who>". A row with no
evidence is not answered.

| # | Question | Where the evidence lives |
|---|---|---|
| 1 | **Who reads what this creates?** Search by the resource's *role*, not only its new name: the flows that already need this kind of resource (e.g. "the merchant's wallet" for a payment) and which name/product/category they look it up by. "No readers of the new name" is a finding, not a pass: it usually means the existing readers use an older name and the new resources are orphans. | grep the new name AND the role (`grep -rniE '<role>|<category>' <business logic dir>`, including misspellings and local-language terms), the spec's open questions |
| 2 | **How is it turned off in prod without a deploy?** A side effect that creates money accounts needs a config toggle or flag, default off, until #1 is settled. Name it or flag its absence as blocking. | app config, feature-flag service |
| 3 | **What is treated as success that isn't a 2xx?** "Already exists", "duplicate", "not found on delete" mapped to success must prove the existing resource matches — or say why a mismatch is harmless. | error-code checks in the usecase |
| 4 | **Does the request carry every field the spec lists?** Diff the sent fields against the RFC/API contract table. Missing fields need a follow-up path (who fills them, when). | RFC field table vs request builder |
| 5 | **What happens to a record that can never succeed?** A 4xx that won't change (KYC, validation) retried every run is a poison record. Require an attempt cap, a terminal status, or a backoff — not just "it retries". | the sweep query and its status filter |
| 6 | **Does the release cover every deployable touched?** Map changed packages → the binaries/services that include them → how each gets deployed (pipeline jobs, commit tags, manual steps). Check recent commit subjects on the main branch as well as the CI config. A shared library or language-version bump touches every deployable. | build entrypoints (e.g. `cmd/*`), CI config, git log subjects |
| 7 | **Is every timeout/limit tied to a number?** A per-call timeout, run cap, or failure threshold needs a measured latency or volume (p99, batch size) — or "guess, verify with <owner>". | logs, dashboards, upstream team |
| 8 | **Who else sees a new status/enum value?** APIs, events, and other teams' clients receiving a new value they never handled. Name the consumers and how they're told. | DTOs, event payloads, status endpoints |
| 9 | **Does the dependency bump stand alone?** Unreleased versions (e.g. Go pseudo-versions), language-version bumps, and large upstream ranges belong in their own PR with the CI image checked. | dependency manifest diff (`go.mod`, `package.json`, …), CI image tag |

Then add the usual mechanics — they're quick once the contract is done:
unconditional status writes (`WHERE status = <expected>`), unbounded or
unordered sweeps, outage classification mixing local and remote errors,
external calls inside DB transactions, comments that contradict the call
order.

## Output shape

```
**Blocking**   — any row of #1, #2, #5, #9 that fails, plus mechanics that lose or corrupt data
**Should fix** — remaining failed rows and mechanics
**Nits**
**Contract**   — the 9 rows, one line each: answer + evidence
```

Put the Contract section last so the verdict leads, but never drop it: it is
what shows the review left the diff.

## Common mistakes

| Mistake | Fix |
|---|---|
| Reviewing only `git diff` | Rows 1, 4, 6, 8 are answered outside the diff by design |
| "Retries on next run" accepted as resilience | Ask row 5: what stops a record that never succeeds |
| Treating a successful staging call as end-to-end proof | It proves the write; row 1 proves anyone uses it |
| Deploy steps read from the CI config alone | It may not show tags or manual steps the team relies on; read recent merged subjects |
