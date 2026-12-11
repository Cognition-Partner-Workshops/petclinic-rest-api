# Spring PetClinic REST: Java → Go migration

This directory documents a phased migration of the Spring Boot PetClinic REST API to Go. The Java code is unchanged. The
Go service lives in [`go/`](../../go), answers on the same `/petclinic/api/...` URLs and shares the same PostgreSQL schema,
so traffic can move one endpoint group at a time.

**Result:** on the same database, Go matches Java on **225/225** contract requests, and the repository's Postman suite
passes against both (7 requests, 12 assertions, 0 failures each).

| Phase | Outcome | Document |
|---|---|---|
| 0. Discovery & baseline | Java built and tested (227 tests pass), Postman suite passes on H2 and PostgreSQL. Inventory of 35 operations, 9 tables, validation, errors, security, profiles. A contract recorder was written because Postman covers only 7 calls. | [00-inventory.md](00-inventory.md) |
| 1. Architecture & mapping | Side-by-side strangler migration on a shared PostgreSQL schema. Stack: `net/http` + chi, pgx with hand-written SQL, an in-repo validator, env config, `slog`, Java's SQL scripts embedded. Includes a Spring → Go mapping table. | [01-architecture.md](01-architecture.md) |
| 2. Scaffolding & data layer | Go module, config, connection pool, `db.InTx` transactions, embedded schema (byte-for-byte check against Java), models with Java's sort orders, repositories for all 7 areas, PostgreSQL-backed tests. | code: `go/internal/{config,db,model,repository}` |
| 3. Service & API layer | All operations: handlers, DTO mapping, lenient Jackson-style JSON reading, Bean Validation messages, ProblemDetail errors with Java exception titles, Basic auth + roles, CORS, health. | code: `go/internal/{service,api,validate,apperr}`, `go/cmd/petclinic` |
| 4. Parity verification | Newman on both services (identical). Contract suite extended to 225 requests: 225/225 identical. Three gaps found and fixed (actuator health body, Spring Security headers, CORS preflight headers — the last found by a live browser side-by-side run). Remaining scope differences explained. | [04-parity-report.md](04-parity-report.md) |
| 5. Cutover readiness | Go Dockerfile (distroless), side-by-side compose with a strangler router, Makefile, measured comparison: 575 MB → 22 MB image, 4.2 s → 0.29 s startup, 380 → 2.5 MiB idle memory. | [05-cutover.md](05-cutover.md) |

## Quick start

```bash
make java-image go-image   # build both images
make up                    # postgres + Java :9966 + Go :9977 on one database
make up-router             # optional strangler router :8080 (vets/specialties/pettypes → Go)
make down
```

Go tests: `cd go && PETCLINIC_TEST_DATABASE_URL=postgres://user:pass@localhost:5432/db?sslmode=disable go test ./...`.
Each database test creates and drops its own database, and these tests are skipped when the variable is unset.

## Parity tooling

`parity/contract_diff.py` (Python stdlib only) replays 225 ordered requests against a freshly seeded service and compares
two recordings. It compares status, content type, Location, WWW-Authenticate, CORS and security headers, and the
normalised JSON body. Recordings and reports are in [`evidence/`](evidence).

## Not migrated

- H2, HSQLDB and MySQL profiles, and the JDBC/JPA repository variants. Go supports PostgreSQL only.
- springdoc `/v3/api-docs` and Swagger UI; actuator endpoints other than `health`.
- Known Java bugs are **kept on purpose** for the side-by-side period and listed for fixing after cutover. Examples: 500
  for role denials, plaintext passwords from `POST /api/users`, a visit without a date breaking reads.
