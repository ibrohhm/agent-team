---
name: product-ui-spec
description: Standalone UI page content lister. Auto-detects *-ux.md in CWD, outputs a structured markdown file with full page content for all screens. Run after /product-design. Triggers on "/product-ui-spec".
---

# /product-ui-spec

Reads a UX design doc, outputs a structured markdown file with full page content for all screens ready for design execution.

## Steps

### 1. Resolve UX path

Check ARGUMENTS for `UX_PATH=<path>` override. If not provided, auto-detect:

```bash
pwd
ls <CWD>/*-ux.md 2>/dev/null
```

Zero matches → print and stop:
```
[product-ui-spec] ERROR: No UX file found. Run /product-design first or specify UX_PATH=<path>
```

Multiple matches → print and stop:
```
[product-ui-spec] ERROR: Multiple UX files found. Specify: UX_PATH=<path>
```

Derive `APP_NAME` by stripping `-ux.md` from filename. Set `OUTPUT_PATH` = `<CWD>/<APP_NAME>-screens.md`.

---

### 2. Get screen list

Read `UX_PATH`. In its `## Screen Descriptions` section, every `### <Screen Name>` heading is one screen. If the section is missing or empty, print `[product-ui-spec] FAILED: no screens found in <UX_PATH>` and stop.

---

### 3. Write page content

Write `OUTPUT_PATH`. For every screen, take its full block from the UX doc and output:

```markdown
## <Screen Name>

**Purpose:** <purpose>

**Layout / Key Elements:**
- <element 1>
- <element 2>
- ...

**User Actions:**
- <action 1>
- <action 2>
- ...

**Content Notes:**
<any additional copy, states, or edge cases from the UX doc>
```

Preserve all detail from the UX doc. Do not summarize or omit. Before finishing, check that every screen from step 2 is in the file.

---

### 4. Done

Print:
```
[product-ui-spec] ✓ Screen content written to <OUTPUT_PATH>
```
