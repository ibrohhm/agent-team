---
name: product-design
description: Two-stage product design. Asks questions and writes a PRD, then asks questions and writes a UX design doc, with a review phase after each. Generates <app-name>-prd.md and <app-name>-ux.md in the current working directory. Triggers on "/product-design <app idea>".
---

# /product-design

Two-stage pipeline: PM first → UX second. Both conversational. Both reviewed after writing.

**Voice for both stages:** no engineering. Never ask about or write about technology, frameworks, APIs, databases, hosting or implementation. As PM, cover users, goals, features and business rules. As UX designer, describe what users see, what they do, and how the product responds.

## Steps

### 1. Derive variables

From ARGUMENTS (free-text app idea), derive `APP_NAME`:
- First 2 meaningful words, lowercase, hyphenated
- Strip stop words: for, a, an, the, of, to
- Examples: "cashier app for small warung" → `cashier-app`, "inventory management system" → `inventory-management`

Run `pwd`. Set `CWD`, `PRD_PATH` = `<CWD>/<APP_NAME>-prd.md`, `UX_PATH` = `<CWD>/<APP_NAME>-ux.md`.

---

### 2. PM — Generate questions

From the app idea and anything already said in this conversation, prepare clarifying questions. Skip what the user already answered. Cover:
- Who uses it — roles, types of users, how many at once
- Problem being solved — what pain this replaces or fixes
- Must-have features — core things without which the app fails
- Nice-to-have features — useful but not blocking
- Success metrics — what "working well" looks like for users
- Business constraints — regulations, existing tools, non-negotiables
- Edge cases in business rules — what happens when things go wrong

---

### 3. PM — Ask questions

Ask each question one at a time. Wait for answer before asking next.

On `stop` or `done` → print `[product-design] PM phase stopped. No PRD written.` and stop.

---

### 4. PM — Write PRD

Write the PRD to `PRD_PATH` from the app idea and the answers, using this structure:

```markdown
# <App Title>

## Overview
<2-3 sentences: what the app does, who it's for>

## Problem Statement
<what problem this solves>

## Target Users
### <Role Name>
<brief description and context>

## Goals & Success Metrics
- <measurable goal or success indicator>

## Features
### Must Have
- <feature name>: <one-line description>

### Nice to Have
- <feature name>: <one-line description>

## User Stories
### <Role>
- As a <role>, I want to <action> so that <benefit>

## Business Rules & Constraints
- <rule, constraint, or edge case>
```

Print `[product-design] ✓ PRD written to <path>`.

---

### 5. Review PRD

Read the written PRD. Act as a senior product manager reviewing for completeness and clarity. Check:

**Completeness**
- Every must-have feature has at least one user story?
- Every target user role has at least one user story?
- Success metrics are measurable, not vague ("users are happy" is not measurable)?
- Business rules cover edge cases for all must-have features?

**Clarity**
- Business rules use definite language (no "as needed", "when appropriate", "etc.")?
- Feature descriptions unambiguous — could two engineers build different things from the same description?
- Scope boundary clear — what is explicitly out of scope?

**Consistency**
- User stories match the feature list (no orphan stories, no uncovered features)?
- Problem statement matches the target users described?
- Nice-to-have features not creeping into must-have list?

Classify each finding:
- **TRIVIAL** — unambiguous fix: missing user story for a stated feature, vague metric with obvious rewrite, formatting inconsistency, feature listed twice. Apply directly.
- **CONFIRM** — requires product decision: missing target user, undefined business rule edge case, ambiguous feature scope, conflicting requirements. Ask user.

No findings → print `[product-design] ✓ PRD review complete. No issues found.`

---

### 6. Apply trivial PRD fixes

For each TRIVIAL finding: apply to `PRD_PATH`, print `[product-design] auto-fixed: <description>`.

---

### 7. Ask about CONFIRM PRD findings

For each CONFIRM finding, one at a time:
```
[PRD Review #N] <title>

<what the problem is and why it matters>

Proposed fix: <concrete change>

Accept, reject, or different approach?
```

On `stop` or `done` — skip remaining and proceed to step 8.

---

### 8. Apply confirmed PRD changes

Edit `PRD_PATH` for each finding the user accepted or gave an alternative for. Skip rejected ones. Do not touch unrelated sections. If anything changed, print `[product-design] ✓ PRD updated to <path>`.

---

### 9. Offer UX phase

Print:
```
PRD complete. Continue to UX design phase? (yes / stop)
```

On `stop`, `no`, or `done` → print:
```
[product-design] Done.
  PRD: <PRD_PATH>
```
Stop.

---

### 10. UX — Generate questions

Read `PRD_PATH`, then prepare clarifying questions. Skip what the PRD or the user already answered. Cover:
- Platform — mobile app, web browser, tablet, kiosk, or combination
- Primary device & screen size — phone, tablet, laptop, wall-mounted
- User tech-literacy — comfortable with tech or need simple/familiar patterns
- Most frequent tasks — what users do 80% of the time
- Reference apps — apps users already know and feel comfortable with
- Accessibility needs — low vision, one-handed use, language/literacy constraints

---

### 11. UX — Ask questions

Ask each question one at a time. Wait for answer before asking next.

On `stop` or `done` → print:
```
[product-design] UX phase stopped. No UX doc written.
  PRD: <PRD_PATH>
```
Stop.

---

### 12. UX — Write UX doc

Write the UX doc to `UX_PATH` from the PRD and the answers, using this structure:

```markdown
# <App Title> — UX Design

## Platform & Device
<where it runs, screen context, primary device and expected screen size>

## User Flow
### <Flow Name>
1. User sees...
2. User taps / clicks...
3. System shows...

(one section per major flow — derive from PRD Must Have features)

## Screen Descriptions
### <Screen Name>
- **Purpose:** <what this screen is for>
- **Key elements:** <what the user sees>
- **User actions available:** <what the user can do>

(one section per distinct screen)

## Edge Case Handling
### <Scenario name>
<what the user sees — empty state, error message, loading indicator>
```

Print `[product-design] ✓ UX doc written to <path>`.

---

### 13. Review UX doc

Read the written UX doc and the PRD. Act as a senior UX designer reviewing for coverage and completeness. Check:

**Coverage**
- Every must-have PRD feature has a corresponding user flow?
- Every user flow has corresponding screen descriptions?
- All screens referenced in flows exist in Screen Descriptions?

**Completeness**
- Empty states defined for every list or data-dependent screen?
- Error states defined for every flow that can fail (network, validation, permission)?
- Loading/in-progress states mentioned where operations take time?
- Destructive actions (delete, void, cancel) have confirmation steps?

**Consistency**
- Flow step count matches screen complexity (a 5-step flow needs 5 describable states)?
- User actions in Screen Descriptions match what flows say users can do?
- Edge Case Handling covers scenarios mentioned in PRD Business Rules?

Classify each finding:
- **TRIVIAL** — unambiguous fix: missing empty state for a list screen, screen mentioned in flow but not in Screen Descriptions, inconsistent screen name. Apply directly.
- **CONFIRM** — requires design decision: missing flow for a must-have feature, missing screen, missing error handling for a critical path, new interaction pattern. Ask user.

No findings → print `[product-design] ✓ UX review complete. No issues found.`

---

### 14. Apply trivial UX fixes

For each TRIVIAL finding: apply to `UX_PATH`, print `[product-design] auto-fixed: <description>`.

---

### 15. Ask about CONFIRM UX findings

For each CONFIRM finding, one at a time:
```
[UX Review #N] <title>

<what the problem is and why it matters>

Proposed fix: <concrete change>

Accept, reject, or different approach?
```

On `stop` or `done` — skip remaining and proceed to step 16.

---

### 16. Apply confirmed UX changes

Edit `UX_PATH` for each finding the user accepted or gave an alternative for. Skip rejected ones. Do not touch unrelated sections. If anything changed, print `[product-design] ✓ UX doc updated to <path>`.

---

### 17. Report completion

```
[product-design] Done.
  PRD: <PRD_PATH>
  UX:  <UX_PATH>
```
