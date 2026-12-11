# Phase 5 — Cutover readiness

## What ships

| Artifact | Purpose |
|---|---|
| `go/Dockerfile` | Two-stage build: `golang:1.24-alpine` compiles a static binary (`CGO_ENABLED=0`, stripped). It runs on `gcr.io/distroless/static-debian12:nonroot`: no shell, no package manager, non-root user. |
| `docker-compose.side-by-side.yml` | PostgreSQL 16.3, Java (`:9966`), Go (`:9977`) on **one shared database**, plus an optional `router` profile (nginx, `:8080`) |
| `docker/nginx-strangler.conf` | Strangler router. `vets`, `specialties` and `pettypes` go to Go; everything else goes to Java. The response header `X-Served-By` shows which service answered. |
| `Makefile` | `make help` lists the targets: build/test/image for both stacks, `up`, `up-router`, `down`, parity recording, `measure` |
| `docker/measure.sh`, `docker/load.py` | The measurement script used for the numbers below |

## How to run both services

```bash
make java-image go-image        # springcommunity/spring-petclinic-rest:latest (Jib) and petclinic-go:latest
make up                          # postgres + Java on :9966 + Go on :9977, same database
make up-router                   # optional: strangler router on :8080
curl localhost:9966/petclinic/api/pettypes        # Java
curl localhost:9977/petclinic/api/pettypes        # Go, same answer
curl -i localhost:8080/petclinic/api/vets         # X-Served-By: go
curl -i localhost:8080/petclinic/api/owners       # X-Served-By: java
PETCLINIC_SECURITY_ENABLE=true make up            # both services with Basic auth (admin/admin from the seed data)
make down
```

Both services write to the same tables, so a pet type created through Go is visible immediately through Java. This was
checked with `POST :9977/petclinic/api/pettypes` followed by `GET :9966/petclinic/api/pettypes/7`.

Go configuration (environment variables): `PORT` (9977), `PETCLINIC_DATABASE_URL`, `PETCLINIC_SECURITY_ENABLE` (false),
`PETCLINIC_CONTEXT_PATH` (`/petclinic`), `PETCLINIC_DB_INIT` (true), `PETCLINIC_LOG_LEVEL` (info). In the compose file,
Go runs with `PETCLINIC_DB_INIT=false` and starts after Java is healthy, because Java owns the schema while both run.

## Measured comparison

Measured on this machine (8 vCPU, 31 GB RAM, Docker 29.10.0) with `make measure`. Raw output:
[evidence/measurements.txt](evidence/measurements.txt).

| Metric | Java (Spring Boot 4.0.6, JRE 17) | Go 1.24 | How measured |
|---|---|---|---|
| Container image size | 575.4 MB | 21.6 MB | `docker image inspect --format {{.Size}}`; Java image built by the project's Jib config |
| Build artifact | 75.1 MB jar | 11.3 MB static binary | `ls -l` |
| Startup to first healthy response (median of 5) | 4,225 ms (range 4,021–4,779) | 286 ms (range 260–443) | `docker compose up` of the service until `GET /actuator/health` returns 200, schema already present; includes container creation |
| Memory, idle 30 s after ready | 379.9 MiB | 2.5 MiB | `docker stats --no-stream` |
| Memory after 5,000 GET requests (8 concurrent) | 414.1 MiB | 8.8 MiB | same; requests via `docker/load.py`, 0 errors on both |
| Hand-written source, non-blank lines | 4,711 (85 files) | 3,099 (16 files) | `src/main/java` vs non-test `go/**/*.go` |
| Generated source (not counted above) | 5,330 (31 files, OpenAPI generator) | 0 | `target/generated-sources` |
| Test source, non-blank lines | 2,341 (21 files) | 862 (9 files) | `src/test/java` vs `go/**/*_test.go` |
| Direct third-party dependencies | Spring Boot starters, MapStruct, springdoc, JDBC drivers | 3 (`chi`, `pgx`, `x/crypto`) | `pom.xml`, `go.mod` |

Notes on reading these numbers:
- Memory is the container's cgroup usage. The JVM ran with Jib's default settings (no `-Xmx`). It reserves heap upfront, so
  a tuned JVM would use less, but it was not measured here.
- The load step is a warm-up so the memory reading isn't taken on an idle process. It is not a throughput benchmark. The
  client was a single-process Python script, so timings mostly reflect the client.
- Java's 227 tests and Go's 46 tests are not comparable one to one. Most of Go's behaviour checking is in the
  225-request contract suite (`parity/`), which tests both services.

## Cutover plan (strangler fig)

1. **Shadow (now).** Run both services against the shared database. Keep running `parity/contract_diff.py` in CI against
   fresh databases, so any Java change that breaks parity fails the build.
2. **Read-only endpoint groups first.** Route reference data to Go with the router: `vets`, `specialties`, `pettypes`
   (already the default in `nginx-strangler.conf`). Watch error rates and latency per upstream, using `X-Served-By`.
3. **Writes, one group at a time.** Then move `visits`, `pets`, `owners`, and finally `users`. Both services use the same
   tables and sequences, so ids stay consistent whichever service creates a row.
4. **Schema ownership moves to Go.** When Java gets no traffic, set `PETCLINIC_DB_INIT=true` on Go (start-up init uses an
   advisory lock) and stop Java.
5. **Fix the bugs we copied on purpose**, with client sign-off, now that clients see only Go. The list is in
   [04-parity-report.md](04-parity-report.md#java-behaviour-reproduced-on-purpose-fix-after-cutover). Examples: 403
   instead of 500 for role denials, hashing passwords in `POST /api/users`, 400/404 instead of 500 for bad input.

**Rollback** at any step: remove the endpoint group from the router regex and reload nginx. No data migration is needed,
because Java and Go never stop sharing the database.

## Not covered by this phase

- No production deployment, TLS or secrets management. The compose file uses the Java project's local demo credentials.
- No CI wiring for the Go module or the parity suite yet. The commands are in the Makefile, ready to add to a pipeline.
