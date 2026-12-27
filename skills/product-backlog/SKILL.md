---
name: product-backlog
description: Standalone backlog generator. Auto-detects *-prd.md, *-ux.md, and *-tech-spec.md in CWD, or accepts explicit paths. Writes epics and tickets with priority and story points, without Q&A. Triggers on "/product-backlog".
---

# /product-backlog

Standalone stage. Reads PRD, UX doc, and tech spec from CWD. Writes a flat product backlog in markdown.

## Steps

### 1. Derive paths

Check ARGUMENTS for explicit overrides first:
- If ARGUMENTS contains `PRD_PATH=<path>` — use that value
- If ARGUMENTS contains `UX_PATH=<path>` — use that value
- If ARGUMENTS contains `TECH_SPEC_PATH=<path>` — use that value

For any path not explicitly provided, auto-detect from CWD:

```bash
pwd
```

Set `CWD` = output of `pwd`.

```bash
ls <CWD>/*-prd.md 2>/dev/null
ls <CWD>/*-ux.md 2>/dev/null
ls <CWD>/*-tech-spec.md 2>/dev/null
```

**Auto-detection rules:**
- Zero matches → print error and stop (see step 2)
- Exactly one match → use that path
- Multiple matches → print error and stop (see step 2)

---

### 2. Validate all three files exist

If any file is missing or unresolvable, print the specific error and stop:

```
[product-backlog] ERROR: No PRD file found in CWD. Run /product-design first or specify PRD_PATH=<path>
[product-backlog] ERROR: Multiple PRD files found. Specify: PRD_PATH=<path>
[product-backlog] ERROR: No UX file found in CWD. Specify UX_PATH=<path>
[product-backlog] ERROR: Multiple UX files found. Specify: UX_PATH=<path>
[product-backlog] ERROR: No tech spec found in CWD. Run /product-tech-spec first or specify TECH_SPEC_PATH=<path>
[product-backlog] ERROR: Multiple tech spec files found. Specify: TECH_SPEC_PATH=<path>
```

---

### 3. Derive APP_NAME and OUTPUT_PATH

Strip `-prd.md` suffix from PRD filename to get `APP_NAME`.

Example: `cashier-app-prd.md` → `APP_NAME` = `cashier-app`

Set `OUTPUT_PATH` = `<CWD>/<APP_NAME>-backlog.md`

---

### 4. Read all three documents

Get the app scope, flows and edge cases from the PRD and UX doc. Read the tech spec for architecture decisions and constraints that affect complexity, and use them to calibrate story points (e.g. if it describes conflict resolution for offline sync, that ticket is 8pts, not 5pts).

If a document cannot be read, print `[product-backlog] FAILED: <reason>` and stop.

### 5. Derive epics

Derive epics from the PRD Must Have features. Give each a short, clear name:

| PRD Feature | Epic Name |
|-------------|-----------|
| Product catalog | Catalog |
| Transaction recording | Transaction |
| Discounts and tax | Pricing |
| Multi-device / auth | Auth |
| Bilingual interface | Settings |

### 6. Generate tickets

- Convert each PRD user story into one ticket
- Expand complex UX flows (multi-step flows, approval flows, offline sync) into 2-3 sub-tickets where a single story would be too large to estimate reliably
- Include tickets for key edge cases from the UX "Edge Case Handling" section (assign Medium or Low priority)

### 7. Assign priority

| Priority | When to assign |
|----------|---------------|
| High | PRD Must Have feature, core user flow |
| Medium | PRD Nice to Have, or supporting feature |
| Low | Edge case handling, UX polish, optional flows |

### 8. Assign story points

| Points | What it covers |
|--------|----------------|
| 1 | Single screen or form, no logic |
| 2 | Screen + simple logic (e.g. calculate change) |
| 3 | Screen + business rule (e.g. discount + tax combined) |
| 5 | Multi-step flow (e.g. void request → owner approval) |
| 8 | Complex feature with edge cases (e.g. offline sync) |
| 13 | Epic-level complexity — split into sub-tickets instead |

### 9. Write the backlog

Write the backlog to `OUTPUT_PATH` using this exact structure:

```markdown
# <App Title> — Product Backlog

## Summary
- Total tickets: <n>
- Total story points: <n>
- High priority: <n> tickets (<n> points)
- Medium priority: <n> tickets (<n> points)
- Low priority: <n> tickets (<n> points)

---

## <Phase or Section Name>

- [ ] #01 | <Epic> | High | 3pt | Short imperative description
- [ ] #02 | <Epic> | High | 5pt | Short imperative description
- [ ] #03 | <Epic> | Medium | 2pt | Short imperative description
```

**Ticket format rules:**
- Number as `#NN` (zero-padded, sequential across all phases)
- Description: short imperative phrase (not full user story), max ~80 chars. Use em dash `—` to separate sub-context where helpful (e.g. `Login screen — PIN entry + Start Shift button`)
- Points suffix: `1pt`, `2pt`, `3pt`, `5pt`, `8pt`
- One ticket per line — no sub-bullets

**If the tech spec defines a multi-phase development approach** (e.g. FE-first with mock data, then backend integration), split the backlog into matching `##` sections. Phase 1 (FE/mock) tickets come before Phase 2 (integration) tickets. Within each phase: High first, then Medium, then Low; within each priority group by epic.

**If no phase structure is defined**, use a single `## Backlog` section with the same sort order.

### 10. Report

Check that the Summary totals match the tickets, then print:
```
[product-backlog] ✓ Backlog written to <path>
```
