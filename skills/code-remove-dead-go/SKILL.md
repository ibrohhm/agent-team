---
name: code-remove-dead-go
description: Use when a Go method, struct field, or type in any Go codebase is suspected unused — user asks "is this used", "is this dead code", "what calls X", "check if this method is still called", or asks to remove a method/field/type once confirmed dead. Traces the real call graph up through DI wiring to a live entrypoint (HTTP/gRPC route, message consumer, cron job, CLI command) before treating anything as dead, since being wired into a container struct is not proof of use.
---

# Removing dead Go code

## Core principle

Grepping direct callers isn't enough. A method can be registered on an
interface, injected into a handler struct, and still never execute — the
handler may call a same-named method on a *different* usecase. Trace up
to a real entrypoint (route registration, message consumer, cron job, CLI
command, `main`) before calling anything dead.

**Library packages:** an exported symbol in a module other repos import can be
live with zero callers here. Search the importing repos, or ask, before
removing it.

## Workflow

1. **Grep direct callers** of the suspect method: `grep -rn "\.MethodName(" --include="*.go" | grep -v _test.go`.
2. **If only self-referential or test-only**, trace upward:
   - Find the interface it satisfies and the struct's constructor (`NewX`).
   - Find where that constructor's result is assigned in the DI/wiring layer (container struct, wire/fx providers, or `main`).
   - Find the delivery/handler that holds that field, and **read the handler body** — confirm it actually calls this method, not a same-named method on a sibling usecase (e.g. a `CreateOrderV2` handler calling `orderV3.Create`, not `orderV2.CreateOrder`).
   - Confirm the handler is reachable from route, consumer, or job registration.
3. **Map the dead chain**: for the confirmed-dead method, list every private helper it calls, and confirm each helper has no OTHER caller (`grep -rn "\.helperName(" ...`). Same for struct fields — a field used by both the dead method and a live method must stay.
4. **Check request/response types the dead method used exclusively** (e.g. its param struct, its return struct, any `Convert()`-style method on that return struct). `grep -rn "\bTypeName\b" --include="*.go" .` across the WHOLE repo, not just the package — a zero-hit-outside-declaration type is dead too, even if a unit test still exercises it in isolation (that test is testing dead code and should go with it).
5. **Remove**: dead method(s) → helpers reachable only from them → struct fields used only by that chain → dead request/response types → interface method slot → constructor initialization lines for those fields.
6. **Regenerate mocks** if an interface changed: use the repo's own command (`make` target, `go generate`), or its mock tool directly (e.g. `mockgen -source=<file> -destination=<mock file> -package=mocks`).
7. **Trim tests**: delete test functions for removed methods (including tests that only exercise a dead type directly), keep tests for what remains, fix now-unused imports.
8. **Verify**: `go build ./...`, `go vet ./...`, then `go test` on the touched package, then the wider suite. A SIGSEGV/GC crash that disappears when the package is run in isolation is toolchain flake, not a regression — don't chase it.

## Common mistakes

- Treating "assigned in the DI container" as proof of use — always read the actual handler/consumer body.
- Deleting a struct field shared between a dead method and a live one.
- Assuming two identically-named methods on different receiver types are the same method (`setTitle` on `orderV2` vs `order` are unrelated).
- Skipping mock regeneration after an interface method is removed.
- Forgetting the tests: a removed method's test functions won't compile once the method is gone.

## Real-world impact

In one order service, `orderV2.CreateOrder` looked live — wired into DI, called
`GenerateToken` on a real gateway client, had 7 helper methods and 22
struct fields. Reading the actual `CreateOrderV2` HTTP handler showed it
called `orderV3.Create` instead. The whole `CreateOrder` chain was
unreachable; removed it, shrank the struct to 2 live fields, regenerated
the mock, verified with build/vet/test.
