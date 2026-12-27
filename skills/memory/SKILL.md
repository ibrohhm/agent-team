---
name: memory
description: Saves and recalls project and domain knowledge — service or app behavior, cross-service flows, team rules, setup gotchas — in the agent-memory Obsidian vault. Use when the user wants something remembered — "remember that ...", "save this to memory", "don't forget ...", "note that ...", "add to memory" — or wants a past fact back — "what do I know about ...", "did we decide ...", "check memory for ...", "what's in memory about ...". Requires the agent-memory MCP server.
---

# memory

Persistent facts across projects, stored in the `agent-memory` Obsidian vault at `~/agent-memory`.

Two paths. Save when the user states a fact to keep. Recall when the user asks what is already known.

## Preflight

Confirm the agent-memory MCP tools are available before anything else.

The tool prefix depends on how the server was loaded — `mcp__agent-memory__*` from a project `.mcp.json`, `mcp__plugin_agent-team_agent-memory__*` when the plugin is installed. Match on the `agent-memory__` suffix, not the full name. The rest of this skill writes tools bare (`write_note`, `search_notes`); use whichever prefix is live.

If no such tools exist, stop and report:

> agent-memory MCP not available. Run `mkdir -p ~/agent-memory/{services,flows,rules,global}` and restart Claude Code.

Never fall back to writing files with Write or Bash. That bypasses the vault and the two copies drift.

## Scope

Save and Recall below can both fire without a trigger phrase — the agent judges when a fact is durable enough to save, or when a task is domain-relevant enough to check first. This is session-scoped: it applies within an ongoing conversation, not inside a one-shot invocation that gets no self-reflective turn.

## Where facts go

Facts are filed by subject — what the fact is about — not by the shape of the fact.

| Location | Holds |
|---|---|
| `services/<repo-name>/` | facts owned by exactly one service, app or repo. Created on demand. |
| `flows/` | a flow that spans services (checkout → payment → vendor call → callback). |
| `rules/` | team or org rules binding across services (Kafka conventions, no cross-service DB reads, PR conventions). |
| `global/` | owned by no service and binding no service — chiefly how the user wants Claude to work. |

These four are the only top-level locations. Do not invent a fifth.

Test in order: does exactly one service, app or repo own this fact? → `services/<name>/`. Does it describe a path through several services? → `flows/`. Does it constrain how services are built? → `rules/`. Otherwise → `global/`.

Ambiguous: pick one. Do not copy into two — a wrong folder is fixable with `move_note`, duplicates are not.

The folder path is the scope. There is no `scope` frontmatter field.

## Note format

```markdown
---
kind: gotcha
date: 2026-07-27
tags: [payment, callback, vendor]
---

Payment vendor callback retries 3x then stops.

**Why:** vendor doc section 4.2; no DLQ on their side.
```

- `kind` — one of `decision`, `convention`, `gotcha`, `flow`, `rule`, `preference`. A second axis, not a restatement of the folder: it answers "show me every gotcha across all services".
- `date` — ISO, the day the fact was saved
- `tags` — lowercase, 2-4, the words a future search would actually use

Filename: kebab-case slug of the fact's **subject**, max 40 chars, `.md`. Slug what the note is about, never the value the note currently reports — values get superseded and the filename is then a lie. `vendor-callback-retry-policy`, not `vendor-callback-retries-3x`. Same rule for counts, versions, dates, and status words like `pending` or `disabled`.

Link related notes with `[[note-name]]`; a `flows/` note should link the service notes it crosses. A dangling link is fine — it marks a fact worth writing later.

## Save

### 0. Autonomous trigger

Save without waiting for a trigger phrase when the current turn produces or confirms a durable fact about a project or its domain. Check it against the `kind` taxonomy:

| kind | autonomous trigger |
|---|---|
| `gotcha` | investigation/debugging surfaces non-obvious service behavior — not re-derivable by reading the code, only found via logs/vendor docs/trial |
| `decision` | user and agent land on a choice with future consequence (architecture pick, scope cut) |
| `convention` | a pattern confirmed as team-standard, not a one-off |
| `rule` | a constraint stated as binding across services ("never X", "always Y") |
| `flow` | a multi-service path traced and confirmed correct |
| `preference` | how the user wants Claude to work in a specific project or domain (personal working-style prefs stay in built-in Claude memory, not here) |

Skip the save if any apply:
- Derivable by reading current code/config — file paths, current values, architecture visible in the repo
- Session-ephemeral — in-progress task state, this-turn-only context
- Not confident it's still true — no speculative or unconfirmed claims

When triggered this way, run steps 1-6 below unchanged. Report the result of step 6 as a trailing one-liner in the response, not a separate "invoking memory skill" announcement.

### 1. Extract the fact

Strip the trigger phrase. `remember that vendor callbacks retry 3x` yields the fact `vendor callbacks retry 3x`.

One fact per note. If the prompt carries several unrelated facts, write several notes.

Too vague to file — bare `remember that`, or a pronoun with no referent — ask what to remember. Do not write a junk note.

### 2. Pick the location

Apply the test in "Where facts go".

For a service fact, get the candidate name from the fact itself, or from the current repo:

```bash
basename "$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
```

Then check what already exists:

```
list_directory  path: services
```

Reuse a listed folder when it names the same service. Only create a new one when nothing matches — this is what keeps `order-service/` and `orders/` from both existing.

If the service name is not a real repo in the workspace, do not create a folder for it. File the fact under `flows/`, `rules/`, or `global/` by what it does.

### 3. Set frontmatter

```bash
date +%Y-%m-%d
```

Choose `kind` from the six values. Choose 2-4 lowercase `tags`. Derive the filename slug from the fact.

### 4. Check for a near-duplicate

```
search_notes  query: <2-4 distinctive terms from the fact>
```

Read any hit with `read_note` before deciding. Three outcomes:

- **Same fact, same content** — no write. Report `already known: <path>`.
- **Same subject, different claim** — supersede, step 5a.
- **No hit, or a hit about a different subject** — new note, step 5b.

### 5a. Supersede

`patch_note` on the existing note: replace the body with the new fact, keep the frontmatter but update `date`, and append at the bottom:

```markdown
**Superseded:** <the previous fact, verbatim> (<previous date>)
```

`patch_note` reaches frontmatter as well as body, so the `date` bump is the same tool — match `date: <old>` exactly.

One current truth per note. Never leave two competing claims in one note, and never write a second note for the corrected version.

Then check the filename. If the slug names the value you just changed — an older note written before the subject-slug rule — rename it:

```
move_note  oldPath: <location>/<old-slug>.md  newPath: <location>/<subject-slug>.md
```

`move_note` does not rewrite inbound `[[wikilinks]]`. Before renaming, `search_notes query: <old-slug>` and `patch_note` every note that links to it. Skip the rename when the slug is already subject-shaped — it is the more common case and costs nothing.

### 5b. Write

```
write_note  path: <location>/<slug>.md
            frontmatter: {kind: <kind>, date: <date>, tags: [<tags>]}
            content: <body only>
```

`frontmatter` is its own parameter — pass the object there. Do not paste a YAML block into `content`; the server treats that as body text and the fields never become searchable frontmatter.

### 6. Report

One line: the path written, and whether it was a create, a supersede, or already known.

## Recall

### 0. Autonomous trigger

Check the vault without waiting to be asked when a task touches a known service (a repo in the workspace), a cross-service flow, or a team rule. Derive search terms from the task context (repo name, feature area) and run step 1 below before answering or implementing. Skip this for generic or domain-unrelated work — not every turn needs a vault call.

Recalled facts are claims frozen at write time. Before acting on a `gotcha` or `convention` that names a specific file, function, or config value, verify it against current state rather than trusting the note blind.

Cite results per step 3 below, folded into the normal response — no separate "checked memory" announcement.

### 1. Search

```
search_notes  query: <terms drawn from the question>
```

Drop question words. `what do I know about vendor callbacks` searches `vendor callback`.

Zero hits: try once more with a broader single term. Still zero — say plainly that nothing is stored on the subject. Never answer a recall from your own knowledge and present it as remembered; if you add unstored context, label it as such.

### 2. Read

Cap at the 5 most relevant hits.

```
read_multiple_notes  paths: [<up to 5 paths>]
```

### 3. Answer

Answer the question directly, citing each fact used as `[[note-name]]`. Surface any `**Superseded:**` line when it explains why a fact changed. If two notes conflict, say so and name both — do not average them.
