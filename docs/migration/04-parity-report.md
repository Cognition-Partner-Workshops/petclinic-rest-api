# Phase 4 — Parity verification

**Verdict: parity holds.** On the same PostgreSQL schema and seed data, the Go service answers **225 of 225** contract
requests exactly like the Java app, and the repository's own Postman collection passes against both services with
identical results. No difference remains inside the tested contract; what is deliberately out of scope is listed at the
end.

## How parity was measured

| Item | Java (oracle) | Go (candidate) |
|---|---|---|
| Build | `spring-petclinic-rest-4.0.2.jar`, profiles `postgres,spring-data-jpa` | `go build ./cmd/petclinic` (Go 1.24) |
| Database | fresh `postgres:16.3`, Java's `db/postgres/schema.sql` + `data.sql` | fresh `postgres:16.3`, the same scripts embedded byte for byte |
| Instances | open on `:9966`, `petclinic.security.enable=true` on `:9967` | open on `:9977`, `PETCLINIC_SECURITY_ENABLE=true` on `:9978` |
| Base URL | `/petclinic/api/...` | `/petclinic/api/...` |

Each run starts both services on brand-new databases, because the suites create and delete data and the ids they use
depend on running in order from the seed state.

Two oracles were used:

1. **Postman non-regression collection** (`src/test/postman/`, run with Newman 6): the suite the project already ships.
2. **Contract recorder/differ** (`parity/contract_diff.py`, Python stdlib only): 225 ordered requests. Each response is
   reduced to status, `Content-Type`, `Location`, `WWW-Authenticate`, CORS headers, `Vary`, `Allow`, Spring Security
   headers and the JSON body. `Allow` is compared as a set, because Spring builds it from a hash set and its order
   changes between JVM runs. Values that legitimately change per run are masked: `timestamp`, and the host part of `type`. Top-level lists
   are sorted by `id`, because Java's queries have no `ORDER BY`. Nested lists keep their order, because Java sorts them
   explicitly.

```bash
python3 parity/contract_diff.py record --base http://localhost:9966/petclinic --secure-base http://localhost:9967/petclinic --out docs/migration/evidence/java-pg-contract.json
python3 parity/contract_diff.py record --base http://localhost:9977/petclinic --secure-base http://localhost:9978/petclinic --out docs/migration/evidence/go-pg-contract.json
python3 parity/contract_diff.py diff docs/migration/evidence/java-pg-contract.json docs/migration/evidence/go-pg-contract.json \
  --label-a "Java (PostgreSQL)" --label-b "Go (PostgreSQL)" --report docs/migration/evidence/java-pg-vs-go-pg.md
```

## Results

### Postman collection (Newman)

| Metric | Java (PostgreSQL) | Go (PostgreSQL) |
|---|---|---|
| Requests | 7 / 0 failed | 7 / 0 failed |
| Test scripts | 21 / 0 failed | 21 / 0 failed |
| Assertions | 12 / 0 failed | 12 / 0 failed |
| Data received | 693 B | 693 B |

Raw output: [newman-java-pg.txt](evidence/newman-java-pg.txt), [newman-go-pg.txt](evidence/newman-go-pg.txt).

### Contract diff: 225/225 identical

| Area | Cases | Identical | What is covered |
|---|---|---|---|
| Owners (incl. nested pets/visits) | 77 | 77 | CRUD, last-name prefix search, validation, lenient JSON, media types, cascade deletes |
| Visits | 21 | 21 | CRUD, merge on existing/unknown id, missing pet, validation |
| Vets | 21 | 21 | CRUD, specialty linking/merge, unknown specialties, nested validation |
| Basic auth & roles | 21 | 21 | 401 challenge, wrong password, disabled users, plaintext-password users, role denials, check order |
| Pets | 16 | 16 | read/update/delete, nested visit validation |
| Pet types | 15 | 15 | CRUD, in-use deletes, id validation |
| Specialties | 14 | 14 | CRUD, in-use delete, merge semantics |
| Users | 14 | 14 | role prefixing, duplicates, column-length violations, lenient booleans |
| Null visit date bug | 10 | 10 | an undated visit breaks later reads with `NullPointerException`, as in Java |
| Health, CORS, routing | 16 | 16 | actuator health and content negotiation, CORS simple and preflight (allowed, unmapped method, unknown route, actuator), HEAD/OPTIONS, unknown routes, unsupported methods, `/api/oops` |
| **Total** | **225** | **225** | |

By Java status code: 200 ×50, 201 ×33, 204 ×12, 400 ×40, 401 ×7, 404 ×40, 500 ×43. Nearly half the suite checks error
paths, because that is where the two frameworks differ most.

The full row-by-row table is in [java-pg-vs-go-pg.md](evidence/java-pg-vs-go-pg.md). The raw recordings are
[java-pg-contract.json](evidence/java-pg-contract.json) and [go-pg-contract.json](evidence/go-pg-contract.json).

Repeatability: with the 220-case suite, a second Go run on another fresh database matched the first Go recording in
220/220 cases.

### Context: Java against itself

The 220-case suite against Java on its default H2 profile matches Java on PostgreSQL in only **171/220** cases
([java-h2-vs-java-pg.md](evidence/java-h2-vs-java-pg.md)). Java's own answers change with the database. Comparing Go
with Java on the same PostgreSQL database is therefore the strictest fair test.

## Gaps found and fixed during Phase 4

Phase 4 added 66 edge cases to the 154 recorded in Phase 0, and compared more response headers. Two gaps appeared, and
both were fixed in Go:

| Gap | Java | Go before | Fix |
|---|---|---|---|
| Actuator health body and media type | `{"groups":["liveness","readiness"],"status":"UP"}`; `application/json` when asked for, otherwise `application/vnd.spring-boot.actuator.v3+json`; 500 `HttpMediaTypeNotAcceptableException` for e.g. `text/plain`; `/health/liveness` and `/health/readiness` groups | `{"status":"UP"}`, always the actuator media type, no groups | `health` + `negotiateActuator` in `go/internal/api/router.go` |
| Spring Security response headers | `X-Content-Type-Options`, `X-XSS-Protection: 0`, `Cache-Control`/`Pragma`/`Expires` no-cache, `X-Frame-Options` (`SAMEORIGIN` when security is disabled, `DENY` when enabled) on every response | missing | `securityHeaders` middleware; the differ now compares these headers |

## Browser side-by-side check (after Phase 5)

Java and Go were also driven live from Chromium on one shared PostgreSQL database (`make up-router`), with the two
answers rendered next to each other. Reads, empty 404s, ProblemDetail errors, create-in-one/read-in-the-other and the
nginx router all matched. The browser exposed one gap the differ did not yet compare, now fixed:

| Gap | Java | Go before | Fix |
|---|---|---|---|
| CORS preflight headers | `Vary: Origin, Access-Control-Request-Method, Access-Control-Request-Headers` and `Allow: GET, HEAD, POST, PUT, DELETE, OPTIONS, TRACE, PATCH`; preflights with no matching `/api` route answer 200 with `Allow` only | no `Vary`/`Allow`; 403 `Invalid CORS request` for unmapped methods/routes; CORS headers on actuator preflights | `preflight` in `go/internal/api/router.go` |
| `Vary`/CORS on unsupported media type | none (Spring rejects before `@CrossOrigin` applies) | `Vary` and CORS headers present | `writeError` in `go/internal/api/problem.go` |

The differ now records `Vary`, `Allow` and all `Access-Control-*` headers, and has five more preflight cases.

Earlier gaps found while building Phase 3 were fixed before the first parity run. They include lenient JSON coercion,
the order of validation vs role checks, title mapping for SQLSTATE class 22 errors and leap-day pet-age arithmetic.
Each one now has a contract case.

## Java behaviour reproduced on purpose (fix after cutover)

Go copies these Java bugs so clients see no change during the side-by-side period. Each should be fixed in Go once Java
is retired, together with the clients that depend on it.

| Behaviour | Contract cases |
|---|---|
| Role denial returns 500 `AuthorizationDeniedException`, not 403 | `auth.ownerAdmin.*.forbidden` |
| `POST /api/users` stores passwords verbatim and echoes them; such users cannot log in | `users.add`, `auth.plainPasswordUser` |
| Malformed JSON, wrong media type, bad path ids, unknown routes and unsupported methods return 500 with the Java exception name | `owners.add.malformed`, `owners.get.badId`, `unknown.route`, `method.notAllowed` |
| Integrity violations (unknown pet type, in-use specialty, over-long username) return **404** | `owners.pet.add.unknownType`, `specialties.delete.inUse`, `users.add.longUsername` |
| Deleting an owner also deletes its pets' pet type when no other pet uses it | `owners.delete.exclusiveType` |
| An undated visit makes every later read of that pet, its owner and the lists fail with 500 | `nullDate.*` |
| `/api/oops` is declared in the OpenAPI spec but not implemented | `failing.oops` |

## Not migrated (outside the parity contract)

| Java feature | Go status | Reason |
|---|---|---|
| H2, HSQLDB and MySQL profiles; JDBC/JPA repository variants | PostgreSQL only, one repository implementation | Decided in Phase 1. The schema is shared with Java on PostgreSQL. |
| springdoc `/v3/api-docs` and `/swagger-ui` | not served (500 `NoResourceFoundException`) | Generated documentation, not part of the API. `src/main/resources/openapi.yml` remains the source. |
| Actuator index `/actuator` and endpoints other than `health` | not served | Only `health` is used for orchestration. |
| Spring Boot banner, JMX, `server.*` tuning properties | n/a | Not applicable in Go. |
| Response headers outside the API contract (`Transfer-Encoding: chunked` vs `Content-Length`, reason phrase on the status line) | differ | Transport-level details that HTTP clients do not depend on. |
