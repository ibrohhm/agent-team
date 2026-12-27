---
name: code-endpoint-diagram
description: Generate a simplified PlantUML sequence diagram for a single backend service endpoint (e.g. "GET /v1/orders") by tracing handler/controller -> usecase/service -> repository -> DB. Use whenever the user asks for a plantuml, sequence diagram, or flow diagram for a specific endpoint/route in any backend service, or says things like "diagram this endpoint", "show me the flow for POST /v1/orders", "plantuml for the callback handler". Produces a small, success-path-only diagram (Client, gateway if there is one, service, Database) — not a full technical trace with every internal call.
---

# Endpoint sequence diagram

Traces one endpoint through its layers and emits a small PlantUML sequence
diagram sized for a design doc or PR description — not a full technical
trace. Default output has at most four participants and no error branches;
only widen it if the user asks.

## Inputs needed

- The endpoint (method + path) and which service owns it. If the user only
  names a shorthand ("the order service"), resolve it from the workspace
  `CLAUDE.md` or memory first, don't guess.
- If both are missing (bare "make a sequence diagram"), ask which endpoint.

## 1. Find the route

Grep the delivery/controller layer for the route registration to get the
handler function and any middleware. Match the search to the framework, e.g.
for Go routers:

```bash
grep -rnE "\.(GET|POST|PUT|PATCH|DELETE|Get|Post|Put|Patch|Delete)\(" --include="*.go" . | grep -v _test.go
```

For other stacks, search for route decorators, router files, or file-based
routes.

Note the route's mount prefix (`Group("/v1")`, etc.) — the diagram uses the
full path the gateway forwards to, not just the group-relative one.

## 2. Trace the call chain

Follow the repo's own layering, usually handler/controller -> business logic
(usecase/service) -> data access (repository/adapter). Names differ per repo;
check its `CLAUDE.md` or folder layout. Read the handler, jump to the
business logic method it calls, then to the repository/adapter call that
makes.

Stop tracing once you reach the layer that talks to a database, message broker, or
external API — that's the diagram's last hop. Don't unfold every
helper or private method in between; the diagram collapses each layer to one
arrow.

## 3. Pick the gateway participant

Check the workspace or repo `CLAUDE.md` for which API gateway fronts the
service. If there are several, infer from the endpoint's nature (internal
admin CRUD vs. customer-facing API) or its auth middleware. If genuinely
unclear, ask rather than guess — someone will read the diagram literally.

No gateway: drop the `GW` participant and let Client call the service
directly.

## 4. Render the diagram

Up to four participants, success path only, output as a plain ```plantuml```
code block (nothing else needed unless the user asks to save it):

```plantuml
@startuml
title <METHOD> <full path>

actor Client
participant "<gateway>" as GW
participant "<service repo name>" as SVC
database "<database, e.g. PostgreSQL>" as DB

Client -> GW: <METHOD> <public-facing path>
GW -> SVC: <METHOD> <internal path> (<auth note if any, e.g. "static token">)
SVC -> DB: <plain-English description of the query/write — not raw SQL>
DB --> SVC: <what comes back, e.g. "rows" / "inserted id">
SVC --> GW: <status> (<response shape>)
GW --> Client: <status> (<response shape>)
@enduml
```

Keep every arrow label to one short phrase. The DB step is the one place
worth being concrete about *what* is being touched (table names, key filters)
without inlining the actual SQL — `"query orders + order_items
with params"`, not the full `SELECT ... LEFT JOIN ... WHERE`.

Leave out: auth middleware as a separate participant, intermediate
usecase/repo hops as separate participants, alt/error blocks, retries, event
publishes unless the endpoint's whole point is publishing an event (then it's
a fifth arrow from SVC, not a fifth participant).

## When the user asks to remember it

If asked to save the diagram, that's a separate step — use the
`agent-team:memory` skill, not this skill's job.
