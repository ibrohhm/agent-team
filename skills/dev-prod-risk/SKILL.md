---
name: dev-prod-risk
description: Assess worst-case risks for a production activity. Asks dynamic clarifying questions first, then outputs risks categorized by severity with mitigations and a pre-execution checklist. Triggers on "/dev-prod-risk <activity description>".
---

# /dev-prod-risk

Interactive production risk assessment. Asks 3–5 clarifying questions, then writes the assessment. Assess only: do not run the activity or change anything in production.

## Steps

### 1. Validate input

ARGUMENTS must be non-empty. If empty, respond:
```
Usage: /dev-prod-risk <description of production activity>
Example: /dev-prod-risk update VA number via SQL script on payment DB
```
Stop here if ARGUMENTS is empty.

### 2. Generate clarifying questions

Based on ARGUMENTS, generate 3–5 relevant clarifying questions. Questions must be specific to the activity described. Topics to consider (pick what's relevant — do not ask all of these if not applicable):
- Does this require deploying a Kubernetes resource (CronJob, Deployment, etc.)? If yes, have you reviewed the exact manifest or Helm values to confirm only the intended resource is scoped — and not api/consumer pods accidentally bundled in the same chart or apply command?
- Is the deployment pattern non-standard (e.g. one-off CronJob not part of the regular pipeline)? If yes, have you diffed the manifest against the last known-good deploy to confirm no unintended resources are included?
- Is the target Kubernetes namespace isolated from other services?
- Has this passed QA testing?
- Has sanity testing been done?
- Has a database backup been taken?
- Has a dry-run been executed?
- Is there a rollback plan ready?
- Is this scheduled during a maintenance/low-traffic window?
- Are the correct credentials and permissions confirmed?
- Are there downstream services that depend on this change?

### 3. Ask questions one at a time

Ask each generated question individually. Wait for the user's answer before asking the next. Do not batch questions. Store each Q&A pair.

### 4. Find the risks

Identify every plausible worst-case risk. Use the answers to make risks specific, and lower or drop risks they rule out (e.g. QA passed and backup ready).

Consider ALL 6 categories. Do not skip one without checking it.

| Category | What to look for |
|----------|-----------------|
| **Data Integrity** | Wrong rows updated, missing WHERE clause, duplicates, partial commits, data loss, incorrect transformations |
| **Service Availability** | Downtime, connection exhaustion, timeouts, 5xx spikes, degraded throughput, DB lock contention |
| **Cascading Failures** | Downstream service breaks, Kafka consumer chain interrupted, dependent flows fail silently, cache invalidation triggers unexpected load |
| **Deployment Side-effects** | Wrong pod restarted, env config mismatch, unintended service affected, config map overwritten; non-standard deploy (e.g. one-off CronJob) accidentally triggers rollout of api/consumer pods via shared Helm chart or broad `kubectl apply -f` scope |
| **Security & Access** | Credentials/PII exposed in logs, audit trail missed, unauthorized trigger, script run with wrong permissions |
| **Rollback Complexity** | Irreversible migration, no backup taken before change, hard to identify affected rows, rollback requires coordinated multi-service action |

### 5. Set severity

- **Critical** — immediate production impact, data loss possible, requires rollback now
- **High** — major flow broken, urgent action needed within minutes
- **Medium** — partial impact, degraded but functional, action within hours
- **Low** — minor, cosmetic, or easily recoverable

### 6. Report

Output exactly this structure. Omit a severity section if no risks apply at that level. Number risks sequentially across all severity sections.

~~~
## Risk Assessment: <ACTIVITY>

### Critical

**1. <risk title>**
- Category: <category name>
- Affected: <inferred system(s)>
- Mitigation: <concrete mitigation step>

**2. <risk title>**
- Category: <category name>
- Affected: <inferred system(s)>
- Mitigation: <concrete mitigation step>

### High

**3. <risk title>**
- Category: <category name>
- Affected: <inferred system(s)>
- Mitigation: <concrete mitigation step>

### Medium

...

### Low

...

---
**Pre-execution checklist:**
- [ ] <unique actionable step derived from mitigations above>
- [ ] ...
~~~

Rules:
- Be specific: name the actual system, table, or service affected (infer from activity description)
- Mitigation must be a concrete action, not vague advice ("dry-run with SELECT first" not "test before running")
- Checklist: deduplicate and consolidate — list unique actionable pre-execution steps only
- If a category has no applicable risks for this activity, skip it silently
- Do not add commentary outside the output format
