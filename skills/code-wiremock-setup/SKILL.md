---
name: code-wiremock-setup
description: Add or extend WireMock stub mappings for a specific outbound call a service makes (e.g. CustomerClient.ListUsers), covering multiple test-case scenarios (success, error, empty/not-found) so the service can be run locally against real code but mocked upstreams. Use whenever the user wants to mock/stub an external service call for local testing, mentions WireMock, asks to add test cases (success/error/empty) for an endpoint's mock, or wants to run a service locally without touching real vendor/service endpoints.
---

# WireMock test-case setup

Adds stub mappings for one outbound call a service makes, with a mapping per
test-case scenario. WireMock only sees the raw HTTP request (method, path,
headers, body) — it has zero notion of "which test case this is for." Every
case has to be disambiguated by some value the real request already varies,
or the stubs collide silently and one of them wins for every case.

**Where the mappings live:** use the WireMock repo or folder the workspace or
repo `CLAUDE.md` names. Otherwise look for an existing `mappings/` directory.
If there is none, ask where to create it.

## Required inputs

- The exact client method being stubbed (e.g. `CustomerClient.ListUsers`)
  and which scenarios are needed (success / error / empty / not-found / etc).
  If scenarios aren't specified, ask — don't guess how many cases matter.

## Steps

1. **Read the real call, don't guess it.** Find the method in the service's
   HTTP client/repository code for the exact method and URL path (including
   any query params or path-param interpolation like
   `/api/v1/customers/%s`), and how it turns a response into an error —
   often any non-2xx status, but confirm per method, some map differently.
2. **Read the response type**, don't guess field names. The JSON keys in
   your stub body must match the type's serialized names exactly (e.g. Go
   `json:"..."` tags), or the client may silently leave fields empty.
3. **Pick or create the mapping file.** Follow the layout already in use; by
   default, one file per external service, named after the service
   (`customer-service.json`). If a file for that service exists, **append**
   to its `"mappings"` array and leave its other entries as-is. Match the
   existing files' body style: `jsonBody` (a JSON object) or `body` (an
   escaped JSON string). In a new setup, use `jsonBody`:
   ```json
   {
     "mappings": [
       {
         "request": {"method": "GET", "urlPath": "/api/v1/users", "queryParameters": {"username": {"equalTo": "test-user-1"}}},
         "response": {"status": 200, "jsonBody": {"status": "success", "data": []}, "headers": {"Content-Type": "application/json"}}
       }
     ]
   }
   ```
4. **One mapping per scenario**, disambiguated by whatever the real request
   already varies — a query param value, an exact path segment, a header.
   Never add a matcher the real client doesn't actually send just to
   disambiguate; use synthetic-looking values instead (`081200000002`,
   `5000125412`) so nobody mistakes a stub match for real data, and so
   the "normal"/default value can stay a broad catch-all (`urlPathPattern`
   regex, or no query filter) that still answers anything not explicitly
   listed.
   **Exact match vs. catch-all pattern is NOT auto-resolved.** WireMock does
   not reliably prefer an exact `urlPath`/`equalTo` stub over a broader
   `urlPathPattern`/regex stub matching the same request — this failed
   silently once already: an exact-path scenario was written, believed to
   work, and actually fell through to the catch-all's response the whole
   time. Whenever an exact stub must win over a broader one covering the
   same request, set `"priority": 1` on the exact stub(s) and a higher
   number (e.g. `10`) on the catch-all — don't rely on match specificity.
   **Chained calls:** if this endpoint's disambiguating value is itself an
   output of an *earlier* stubbed call (e.g. a `customer_number` that a
   customer lookup resolved to, then gets forwarded as the query param
   to a downstream billing call), your new scenario is only reachable
   through a real end-to-end request if the upstream service's stub also
   resolves some input to that exact value. Check the upstream stub before
   assuming a new downstream scenario is exercisable — it's easy to add
   `CUST-LOCAL-ZERO` to one file and only notice later that nothing ever
   produces it.
5. **Cross-service path collision ≠ this.** If two *different* services
   expose an identical path with nothing to disambiguate (e.g. two vendors
   both `/products`), one shared WireMock instance can't hold both — that
   needs a second instance on a second port, not another mapping. Don't
   reach for a second instance just to cover multiple test cases within one
   service; query/path/header disambiguation (step 4) is enough for that.
6. **Verify the mapping file in isolation** before wiring it into a full
   local run — mount just that one file into a bare `wiremock/wiremock`
   container:
   ```bash
   docker run --rm -d --name wiremock-<service> -p 8081:8080 \
     -v "$PWD/mappings/<service>.json:/home/wiremock/mappings/<service>.json" \
     wiremock/wiremock:<tag the project uses> --global-response-templating
   curl -s http://localhost:8081/__admin/mappings | python3 -m json.tool
   ```
   Confirm the mapping count matches what you wrote, then **curl every
   scenario's exact disambiguating value and check the response body**, not
   just that the container answers — mapping count alone hides the
   exact-vs-catch-all bug above, since a silently-shadowed stub still counts
   toward the total. If the project keeps run targets per service (Makefile,
   scripts), add one the same way. File mappings load at startup: restart
   the container after editing.
7. **Point the consuming service at it.** Override that upstream's base URL
   to the running WireMock instance, run the service, and curl the real
   endpoint per scenario to confirm end to end — this is what makes it "real
   API, mocked upstream" rather than a unit-level mock. Don't assume which
   config file is actually loaded — trace it from the entrypoint rather than
   guessing from a `*.local.*` file that merely exists on disk. Prefer an
   env var or untracked file. If the loaded file is git-tracked, undo your
   URL change afterwards, and only that change, so localhost URLs never land
   in a commit.
8. **Save the scenario table.** Once verified, use the `agent-team:memory`
   skill to record which test value triggers which scenario — otherwise it is
   only visible to someone willing to read the mapping files.

## Out of scope — flag, don't do

- **A shared WireMock repo may be deployed team infra.** Committing or pushing
  mappings there can change what others' environments return. Flag it and
  confirm before doing either.
- This skill mocks a service's **outbound** calls to its upstreams. It does
  not touch the service's own inbound handlers/routes — that's normal code,
  not something to stub.
- Don't edit another service's mapping file to "make room" for a new one —
  each file is scoped to one upstream; if two files seem to need merging,
  that's a sign of the cross-service collision in step 5, not a reason to
  combine files.
