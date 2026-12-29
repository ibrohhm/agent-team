# agent-team

General-purpose Claude Code plugin: skills in `skills/<name>/SKILL.md`, agents in `agents/<name>.md`.

## Scope

- Every skill and agent must work in any repo. No company names, ticket prefixes, internal repos, hosts or ids, including in examples (use `ABC-123`).
- Read company facts from the workspace `CLAUDE.md` at run time. Never write them here.
- A skill that only makes sense at one company goes in that company workspace's `.claude/skills/`, not here.

## Skill Naming

Format: `<group>-<name>`, lowercase kebab-case. The group comes first so related skills sit together in the `/` menu.

| Group | For |
|---|---|
| `dev-` | Taking work from ticket to PR to production |
| `jira-` | Creating and clarifying Jira tickets |
| `product-` | Planning, designing and publishing a product |
| `code-` | Working on existing code: diagram, review, clean up, mock, score |
| `write-` | Rewriting text |
| `learn-` | Learning something new |

- Keep `<name>` to 1-3 short words that say what it does: `dev-ticket`, not `dev-ticket-to-pull-request-flow`.
- No group only for one-of-a-kind skills: `bro`, `memory`. Do not add more without asking.
- Add a new group only when no group fits, and add it to this table.
- The folder name and the `name:` field must match.
- Two skills must not share trigger phrases. If they are close, say in each `description` when to use the other.
- Agents are named `<skill>-<role>` after the skill that uses them: `dev-ship-planner`, `jira-clarify-scope`. Rename them when the skill is renamed.

When you add, rename or remove a skill:

1. Update every `agent-team:<name>` and `/<name>` reference in `skills/`, `agents/`, `README.md`, the company workspace's `CLAUDE.md` and `.claude/skills/`, and `~/.claude/CLAUDE.md`.
2. Update the skill table in `README.md`.
3. Bump the version (see below).
4. Run `claude plugin validate .`.

## When To Use An Agent

Put instructions in the skill by default. Add an agent only when it reads a lot of code, or needs to judge work without having seen how it was made (like `dev-ship-reviewer`). Asking questions and writing one document belongs in the skill.

## Keep Docs Current

With every change, check whether `CLAUDE.md` and `README.md` are still correct, and update them in the same change set without being asked. Skip it when nothing in them is affected.

- `README.md`: what users see — skills, agents, commands, setup, requirements, example output
- `CLAUDE.md`: how to work on this repo — scope, naming, commit and version rules

## Commit Rules

- Never commit without explicit user request
- Never use `git add .` or `git add -A` — stage specific files by name
- Never amend published commits
- Never use `--no-verify` or skip pre-commit hooks

## Version Bump

Whenever you modify any file under `agents/`, `skills/`, or `.claude-plugin/`, bump the version in `.claude-plugin/plugin.json` as part of the same change set. One bump per change set.

| Bump | When | Example |
|---|---|---|
| PATCH | Fix or wording, same commands | `1.0.0` → `1.0.1` |
| MINOR | New skill, or new behavior that breaks nothing | `1.0.1` → `1.1.0` |
| MAJOR | Skill renamed or removed. Ask first | `1.1.0` → `2.0.0` |
