---
name: code-test-score
description: Use when the user wants the unit tests of a Go repo or package scored, graded or checked against targets — "score my unit tests", "how good are our tests", "unit test metrics", "which packages miss the coverage target", "check test quality before the PR". Prints a 0-100 report in the terminal. Not for writing tests, and not for reviewing the tests in one PR diff.
---

# Unit test score

A script does the measuring and the scoring. Do not compute or adjust a number yourself.

## Run

```bash
go run "${CLAUDE_SKILL_DIR}/scripts/score.go" -C <module dir> [-core <dir,dir>] [packages]
```

- `<module dir>` holds `go.mod`. If the user names no repo and the current directory has no `go.mod`, ask which one.
- `[packages]` defaults to `./...`. For one area, pass `./internal/order/...`.
- `-core` marks packages as core domain (80% target). Use it when the user names the critical packages. Otherwise the path decides the role.
- It runs the repo's own tests with `-short -race`, and failed packages a second time. Use a 10 minute timeout.
- It needs Go and a C compiler. It writes nothing to the repo.

## Report

The user does not see command output, so your reply is:

1. The full script output in a code block, unchanged.
2. At most three lines: the weakest check, the first fix worth doing, and any wrong-looking role (`(core)`, `(adapter)`) that `-core` would correct.

If the script lists failing packages, say so before the score. If it exits with an error, show the error and give no score.

Stop there. Change tests only when the user asks.

## How it scores

| Part | Share | Checks (weight) |
|---|---|---|
| Strength | 11/17 | coverage against target (2.0), exported names used in a test, core only (1.0), tests that assert more than `NoError`/`NotNil` (0.8), fuzz test where input is parsed (0.3) |
| Hygiene | 6/17 | same result on rerun (1.0), no `time.Sleep`/`time.Now`/`net.Dial` (0.8), suite speed (0.6), `t.Parallel` where there is no global state (0.5), `t.Helper` in helpers (0.4) |

- Coverage targets: core 80%, service and adapter 60%, infra and config 30%. Mocks and generated code are skipped.
- A flaky package caps Hygiene at 40.
- A package without tests is listed under `NO TESTS`. It does not lower the coverage check, so mention it when the list is long.
- A high score does not prove the tests catch bugs. Mutation score and integration tests are not measured.
