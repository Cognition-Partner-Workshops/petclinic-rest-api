# Phase 1 — Target architecture & mapping

## 1. Strategy: strangler fig, side by side, same database

```
                        ┌──────────────────────────────┐
 clients ──► router ──► │ Java  :9966 /petclinic/api/* │──┐
   (path- or %-based)   └──────────────────────────────┘  │   PostgreSQL
                        ┌──────────────────────────────┐  ├──► (one schema,
                        │ Go    :9977 /petclinic/api/* │──┘    Java's scripts)
                        └──────────────────────────────┘
```

* **Same contract.** Go serves the same paths (`/petclinic/api/...`), JSON shapes, status codes, headers and
  ProblemDetail bodies, so a reverse proxy can shift traffic per endpoint (or per percentage) without client changes.
* **Same database, same schema.** Both services run against one PostgreSQL schema created by the *Java* scripts
  (`src/main/resources/db/postgres/schema.sql` + `data.sql`). The Go service embeds byte-identical copies and runs them
  at start-up exactly like `spring.sql.init.mode=always`; a unit test fails if the copies drift. Java remains the schema
  owner until cutover, so there is never a dual-write or data-sync problem.
* **Move first, fix later.** Go reproduces the Java behaviours listed in [00-inventory §8](00-inventory.md#8-behaviours-found-while-probing-to-be-preserved-then-fixed-after-cutover)
  (including the bugs). Fixes are follow-ups after cutover, when only one implementation must change.
* **Parity gate.** Traffic moves only when the Postman suite passes on both and `parity/contract_diff.py` reports
  identical recordings for Java-on-PostgreSQL vs Go-on-PostgreSQL (Phase 4).
* **Java stays in the repo** untouched; the Go module lives in `go/`.

## 2. Go stack

| Concern | Choice | Why |
|---|---|---|
| Language / runtime | Go 1.24, single static binary | No JVM; small image, fast start (measured in Phase 5). |
| HTTP routing | `net/http` + [`go-chi/chi/v5`](https://github.com/go-chi/chi) | 100% `net/http`-compatible, zero transitive deps, URL params, middleware, and — needed for parity — custom `NotFound`/`MethodNotAllowed` handlers (Java answers both with a 500 ProblemDetail; the stdlib mux would write its own 404/405). |
| DB access | [`jackc/pgx/v5`](https://github.com/jackc/pgx) (`pgxpool`) + hand-written SQL in repository structs | The most used PostgreSQL driver for Go. Explicit SQL keeps behaviour visible: we must reproduce Hibernate's statement *order* (e.g. cascades on delete) so constraint errors happen exactly where Java's do. An ORM (GORM) would add its own, different cascade semantics. |
| Transactions | `db.InTx(ctx, func(q Querier) error)` helper over `pgx.Tx` | One explicit unit of work per service method, mirroring `@Transactional` boundaries. |
| Validation | Small in-repo package `internal/validate` (NotNull, Size, Pattern, custom pet-age rule) | We need Bean Validation's *exact* messages (`size must be between 1 and 30`, `must match "…"`), field paths (`type.name`, `roles[0].name`) and rejected-value rendering. ~100 lines is simpler and more faithful than re-skinning `go-playground/validator` (which also has no regex tag). Go's RE2 supports `\p{L}`, so the OpenAPI regexes are used verbatim. |
| JSON | `encoding/json` + tiny lenient scalar types | Jackson coerces `6085551111` → `"6085551111"` and `"2"` → `2`; `FlexString`/`FlexInt` reproduce that. |
| Passwords | `golang.org/x/crypto/bcrypt` | Reads the `$2a$` hashes produced by Spring's `BCryptPasswordEncoder`. |
| Config | Environment variables with defaults (`internal/config`), stdlib only | 12-factor, container friendly; no profile files needed because only PostgreSQL is supported. |
| Logging | `log/slog` (stdlib), JSON handler | Structured logs, no dependency. |
| Schema/migrations | Reuse Java's idempotent `schema.sql` + `data.sql` via `go:embed`, applied at start-up (`PETCLINIC_DB_INIT=true`) | Single source of truth during coexistence. After cutover, move to a migration tool (e.g. goose) owned by Go. |
| Tests | `testing` + `net/http/httptest`; repository/API tests against a real PostgreSQL (`PETCLINIC_TEST_DATABASE_URL`, started by `make test`) | Same database engine as production; no mocks of SQL behaviour. |

Third-party modules: **3** (chi, pgx, x/crypto). Java's `pom.xml` pulls in Spring Boot, Hibernate, MapStruct,
springdoc, Jackson, OpenAPI generator, etc.

## 3. Spring → Go mapping

| Spring / Java concept | In the Java app | Go equivalent in this migration |
|---|---|---|
| Dependency injection (`@Autowired`, constructor injection, `@Profile` beans) | `ClinicServiceImpl(PetRepository, VetRepository, …)` | Plain constructors wired once in `cmd/petclinic/main.go`: `repo := repository.New(pool)`, `svc := service.NewClinic(pool, repo)`, `api.NewRouter(svc, cfg)`. Interfaces only where a test needs a seam. |
| `@RestController` + generated `*Api` interfaces | `OwnerRestController implements OwnersApi` | `api.Handler` methods `func (h *Handler) addOwner(w, r)` registered on a chi router; route table mirrors `openapi.yml` one-to-one. |
| `@Transactional` / `readOnly=true` | on every `ClinicServiceImpl` method | `db.InTx(ctx, pool, func(q db.Querier) error {...})` — commit on `nil`, rollback on error/panic. Reads use the pool directly. |
| JPA entities + repositories (Spring Data JPA) | `Owner`, `Pet` …, `SpringDataOwnerRepository` | `model.Owner` structs + `repository.Owners` with SQL (`SELECT … WHERE last_name LIKE $1 || '%'`). Collections loaded with one extra query each and sorted like the entity getters. |
| JPA cascades (`cascade = ALL`) | Owner→Pets→Visits, **Pet→Type** | Explicit statements in the same order Hibernate flushes them, inside the transaction. |
| Bean Validation (`@NotNull`, `@Size`, `@Pattern`, `@ValidPetAge`) | generated DTO annotations | `validate.Errors` collector: `v.NotNull("firstName", dto.FirstName); v.Size(…, 1, 30); v.Pattern(…, nameRe)` producing identical messages. |
| Entity validation at flush (Hibernate Validator) | `Owner.telephone` 10 digits, `NamedEntity.name` not empty | Explicit check in the service before insert/update, raising `ConstraintViolationException` (insert) / `TransactionSystemException` (update) titled errors. |
| MapStruct mappers | `OwnerMapper.toOwnerDto(owner)` | Hand-written functions in `api/mapping.go`: `toOwnerDTO(o model.Owner) OwnerDTO`. Compile-time checked, no codegen. |
| `@ControllerAdvice` / `ProblemDetail` | `ExceptionControllerAdvice` | `api/problem.go`: one `writeError(w, r, err)` that maps typed errors (`*validate.Errors`, `db.ErrIntegrity`, `api.JavaError{Title}`) to the same RFC 7807 body, status and `detail` text; `title` keeps the Java exception name because clients match on it. |
| Spring Security HTTP Basic + JDBC users + BCrypt | `BasicAuthenticationConfig` | `api/auth.go` middleware: parse Basic header → load user + roles → `bcrypt.CompareHashAndPassword` → 401 with `WWW-Authenticate: Basic realm="Realm"`; enabled by `PETCLINIC_SECURITY_ENABLE`. |
| `@PreAuthorize("hasRole(...)")` | on each controller method | `requireRoles(h, "OWNER_ADMIN")` wrapper per route; denial produces the same 500 `AuthorizationDeniedException` ProblemDetail as Java. |
| `@CrossOrigin(exposedHeaders=...)` | on controllers | CORS middleware: `Access-Control-Allow-Origin: *`, `Access-Control-Expose-Headers: errors, content-type`, preflight answers. |
| Spring profiles (`h2`, `postgres`, `jdbc`, `jpa`, …) | `application-*.properties` | One code path (PostgreSQL + SQL repositories); remaining knobs are env vars: `PORT`, `PETCLINIC_CONTEXT_PATH`, `PETCLINIC_DATABASE_URL`, `PETCLINIC_SECURITY_ENABLE`, `PETCLINIC_DB_INIT`. H2/HSQLDB/MySQL are not carried over. |
| `server.servlet.context-path=/petclinic/` | | Router mounted under `PETCLINIC_CONTEXT_PATH` (default `/petclinic`). |
| Actuator health | `/actuator/health` | `GET /petclinic/actuator/health` → `{"groups":["liveness","readiness"],"status":"UP"}` (used by Docker health checks). |

Before / after for one endpoint:

```java
// Java — OwnerRestController
@PreAuthorize("hasRole(@roles.OWNER_ADMIN)")
@Override
public ResponseEntity<OwnerDto> getOwner(Integer ownerId) {
    Owner owner = this.clinicService.findOwnerById(ownerId);
    if (owner == null) {
        return new ResponseEntity<>(HttpStatus.NOT_FOUND);
    }
    return new ResponseEntity<>(ownerMapper.toOwnerDto(owner), HttpStatus.OK);
}
```

```go
// Go — internal/api/owners.go
r.With(h.roles(OwnerAdmin)).Get("/owners/{ownerId}", h.getOwner)

func (h *Handler) getOwner(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "ownerId")
	if err != nil { h.fail(w, r, err); return }
	owner, err := h.clinic.FindOwnerByID(r.Context(), id)
	if err != nil { h.fail(w, r, err); return }
	if owner == nil { w.WriteHeader(http.StatusNotFound); return }
	writeJSON(w, http.StatusOK, toOwnerDTO(*owner))
}
```

## 4. Go module layout (`go/`)

```
go/
  cmd/petclinic/main.go        wiring: config → pool → schema init → services → router → http.Server
  internal/config/             env-var configuration
  internal/db/                 pgxpool, InTx, error classification, embedded Java SQL scripts
  internal/model/              domain structs + sorting rules
  internal/repository/         SQL per aggregate (owners, pets, visits, vets, specialties, pet types, users)
  internal/service/            ClinicService + UserService (transaction boundaries, cascades, entity rules)
  internal/validate/           Bean-Validation-compatible rules and messages
  internal/api/                router, DTOs, mapping, handlers, ProblemDetail, auth, CORS
```

## 5. Risks and how they are handled

| Risk | Mitigation |
|---|---|
| Subtle behaviour drift (messages, status codes, ordering) | 154-case contract diff + Postman, run against both services in Phase 4. |
| Schema drift between Java and Go | Go embeds Java's scripts; `TestEmbeddedSchemaMatchesJava` compares bytes. |
| Hibernate-specific side effects (cascade order, ID consumption on failed inserts) | Same statement order inside a transaction; PostgreSQL identities are consumed on rollback just like Hibernate's inserts. |
| Java bugs copied into Go | Listed in the inventory and parity report as post-cutover follow-ups. |
