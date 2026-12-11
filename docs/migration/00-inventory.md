# Phase 0 — Discovery & baseline

Goal: write down exactly what the Java service does today, so the Go service can be held to it.
Everything below was either read from the code or observed by running the Java app on this machine.

## 1. Baseline runs

| Check | Command | Result |
|---|---|---|
| Build + unit/integration tests | `mvn -B package` (Maven 3.9.9, JDK 17) | **227 tests, 0 failures, 0 errors**, `BUILD SUCCESS`, `target/spring-petclinic-rest-4.0.2.jar` |
| Postman non-regression suite vs Java (H2, default profile) | `newman run src/test/postman/petclinic-nonregressiontests.postman_collection.json -e src/test/postman/petclinic-env.postman_environment.json` | **7 requests, 12 assertions, 0 failed** ([output](evidence/newman-java-h2.txt)) |
| Same suite vs Java (`postgres,spring-data-jpa` profile) | same command, Java started with `--spring.profiles.active=postgres,spring-data-jpa` | **7 requests, 12 assertions, 0 failed** |
| Extended black-box contract (new, `parity/contract_diff.py`) vs Java H2 | `python3 parity/contract_diff.py record --base http://localhost:9966/petclinic --secure-base http://localhost:9967/petclinic --out …` | 154 recorded cases ([json](evidence/java-h2-contract.json)) |
| Same contract vs Java PostgreSQL | same, Java on PostgreSQL 16.3 | 154 recorded cases ([json](evidence/java-pg-contract.json)) |
| Java H2 vs Java PostgreSQL | `python3 parity/contract_diff.py diff …` | **125/154 identical** at Phase 0; **171/220** after the suite was extended in Phase 4 — Java already behaves differently per profile ([report](evidence/java-h2-vs-java-pg.md)) |

The existing Postman collection only covers the happy path (2 scenarios, 7 requests). To get a meaningful parity oracle we
added `parity/contract_diff.py`: a stdlib-only Python script that drives an ordered, stateful scenario of 154 requests
(every OpenAPI operation, validation failures, malformed input, missing resources, cascade deletes, Basic-auth and role
checks) against an "open" and a "secured" instance, records status / content-type / `Location` / `WWW-Authenticate` /
CORS headers / JSON body, and diffs two recordings. Timestamps and host names are masked; top-level lists are compared
by id (Java issues no `ORDER BY`).

## 2. Runtime & configuration

| Item | Java today |
|---|---|
| Runtime | Java 17, Spring Boot 4.0.6, embedded Tomcat |
| Port / base path | `9966`, context path `/petclinic`, REST API under `/petclinic/api` |
| Profiles: database | `h2` (default, in-memory), `hsqldb`, `mysql`, `postgres` |
| Profiles: persistence | `spring-data-jpa` (default), `jpa`, `jdbc` |
| Security switch | `petclinic.security.enable=false` (default) / `true` |
| Schema + seed | `src/main/resources/db/<vendor>/schema.sql` + `data.sql`, run on every start (`spring.sql.init.mode=always`); the PostgreSQL scripts are idempotent |
| Other endpoints | `/petclinic/` → 302 to Swagger UI, `/petclinic/v3/api-docs`, `/petclinic/actuator/health` → `{"groups":["liveness","readiness"],"status":"UP"}` |
| CORS | `@CrossOrigin(exposedHeaders = "errors, content-type")` → `Access-Control-Allow-Origin: *`, `Access-Control-Expose-Headers: errors, content-type` |
| Size | 85 main Java files, 5,533 lines (`src/main/java`), plus a 2,168-line `openapi.yml` from which DTOs/interfaces are generated |

## 3. Endpoints (35 OpenAPI operations, 8 tags) and required role

Base path `/petclinic/api`. Roles only apply when security is enabled.

| Tag | Operation | Method + path | Success | Role |
|---|---|---|---|---|
| owner | listOwners (`?lastName=` prefix) | GET `/owners` | 200 / 404 if none match | OWNER_ADMIN |
| owner | addOwner | POST `/owners` | 201 + `Location` | OWNER_ADMIN |
| owner | getOwner | GET `/owners/{ownerId}` | 200 / 404 | OWNER_ADMIN |
| owner | updateOwner | PUT `/owners/{ownerId}` | 204 | OWNER_ADMIN |
| owner | deleteOwner | DELETE `/owners/{ownerId}` | 204 | OWNER_ADMIN |
| owner | addPetToOwner | POST `/owners/{ownerId}/pets` | 201 + `Location: /api/pets/{id}` | OWNER_ADMIN |
| owner | getOwnersPet | GET `/owners/{ownerId}/pets/{petId}` | 200 / 404 | OWNER_ADMIN |
| owner | updateOwnersPet | PUT `/owners/{ownerId}/pets/{petId}` | 204 | OWNER_ADMIN |
| owner | addVisitToOwner | POST `/owners/{ownerId}/pets/{petId}/visits` | 201 + `Location: /api/visits/{id}` | OWNER_ADMIN |
| pet | listPets / getPet / updatePet / deletePet | `/pets`, `/pets/{petId}` | 200 / 204 | OWNER_ADMIN |
| visit | listVisits / addVisit / getVisit / updateVisit / deleteVisit | `/visits`, `/visits/{visitId}` | 200 / 201 / 204 | OWNER_ADMIN |
| pettypes | listPetTypes / getPetType | GET `/pettypes`, `/pettypes/{id}` | 200 | OWNER_ADMIN **or** VET_ADMIN |
| pettypes | addPetType / updatePetType / deletePetType | `/pettypes`, `/pettypes/{id}` | 201 / 204 | VET_ADMIN |
| specialty | list / add / get / update / delete | `/specialties`, `/specialties/{id}` | 200 / 201 / 204 | VET_ADMIN |
| vet | list / add / get / update / delete | `/vets`, `/vets/{id}` | 200 / 201 / 204 | VET_ADMIN |
| user | addUser | POST `/users` | 201 (no `Location`) | ADMIN |
| failing | failingRequest | GET `/oops` | **not implemented** → 500 `NoResourceFoundException` | — |

Observed conventions worth preserving: PUT returns **204 with `Content-Type: application/json` and no body**; DELETE
returns 204 with no content type; "not found" is **404 with an empty body** (not a ProblemDetail); `Location` headers are
relative (`/api/owners/12`).

## 4. Data model, schema and seed data

Tables (identical in all vendor scripts): `owners`, `pets`, `types`, `visits`, `vets`, `specialties`,
`vet_specialties`, `users`, `roles`.

```
owners 1──* pets *──1 types        vets *──* specialties (vet_specialties)
           pets 1──* visits         users 1──* roles
```

| Entity | JSON (DTO) | Notes from the JPA model |
|---|---|---|
| Owner | `id, firstName, lastName, address, city, telephone, pets[]` | pets sorted by name (case-insensitive); `cascade=ALL` to pets |
| Pet | `id, name, birthDate, type{id,name}, ownerId, visits[]` | visits sorted by date **descending**; `cascade=ALL` to visits **and to type** |
| Visit | `id, date, description, petId` | |
| PetType / Specialty | `id, name` | |
| Vet | `id, firstName, lastName, specialties[]` | specialties sorted by name (case-insensitive) |
| User | `username, password, enabled, roles[{name}]` | `ROLE_` prefix added to role names that lack it |

Seed data: 6 vets, 3 specialties, 6 pet types, 10 owners, 13 pets, 4 visits, user `admin` (BCrypt hash) with
`ROLE_OWNER_ADMIN`, `ROLE_VET_ADMIN`, `ROLE_ADMIN`. **The H2 and PostgreSQL seeds differ** (e.g. pet birth dates
2010 vs 2000, visit dates 2013 vs 2008-2011) and **the schemas differ**: H2 declares `ON DELETE CASCADE` and
`NOT NULL` on `visits.visit_date`; PostgreSQL has neither.

## 5. Validation rules (two layers)

**Layer 1 — request DTO (Bean Validation generated from `openapi.yml`)** → 400 ProblemDetail, title `MethodArgumentNotValidException`.

| Field | Rule | Java message |
|---|---|---|
| Owner `firstName` / `lastName` | required, 1..30, `^[\p{L}]+([ '-][\p{L}]+){0,2}$` (lastName also allows a trailing `.`) | `must not be null` / `size must be between 1 and 30` / `must match "<regex>"` |
| Owner `address`, `city` | required, 1..255 / 1..80 | `size must be between 1 and 255` … |
| Owner `telephone` | required, 1..20, `^[0-9]*$` | |
| Pet `name` | required, max 30 | `size must be between 0 and 30` |
| Pet `birthDate` | required; custom `@ValidPetAge` | `Birth date cannot be in the future`, `Birth date cannot be older than 50 years` |
| Pet `type` | required; nested `type.id`, `type.name` (1..80) required | field names `type.id`, `type.name` |
| Visit `description` | required, 1..255; `date` optional; POST `/visits` needs `petId` | |
| PetType / Specialty `name` | required, 1..80; PUT body also needs `id` | |
| Vet `firstName` / `lastName` | required, 1..30, same regexes as owner; `specialties` required | |
| User `username` | required, 1..80; each `roles[i].name` 1..80 | field `roles[0].name` |

Each error item: `{message: "Field '<f>' <msg> (rejected value: <v>)", field, rejectedValue, defaultMessage}`; a null
rejected value is rendered as the string `"null"`.

**Layer 2 — JPA entity validation at flush** (stricter than the DTO): owner telephone must be exactly 10 digits, pet
name must be non-empty. Violations surface as **500**: title `ConstraintViolationException` on insert,
`TransactionSystemException` on update.

**JSON binding (Jackson):** scalars are coerced — `"telephone": 6085551111` and `"type": {"id": "2"}` are accepted;
malformed JSON, an empty body or a bad date string → 500 `HttpMessageNotReadableException`; wrong media type → 500
`HttpMediaTypeNotSupportedException`; non-numeric path id → 500 `MethodArgumentTypeMismatchException`; unsupported
method → 500 `HttpRequestMethodNotSupportedException`; unknown route → 500 `NoResourceFoundException`.

## 6. Error format

All handled errors are RFC 7807 `application/problem+json` built in `ExceptionControllerAdvice`:

```json
{
  "type": "http://localhost:9966/petclinic/api/owners",
  "title": "MethodArgumentNotValidException",
  "status": 400,
  "detail": "The request contains invalid or missing parameters",
  "instance": "/petclinic/api/owners",
  "timestamp": "2026-12-11T10:48:54.422400933Z",
  "schemaValidationErrors": [ { "message": "...", "field": "...", "rejectedValue": "...", "defaultMessage": "..." } ]
}
```

| Exception family | Status | `detail` |
|---|---|---|
| Validation (`MethodArgumentNotValidException`) | 400 | The request contains invalid or missing parameters |
| `DataIntegrityViolationException` (FK / NOT NULL / unique) | **404** | The requested resource could not be processed due to a data constraint violation |
| Anything else | 500 | An unexpected error occurred while processing your request |

`title` is the simple class name of the Java exception — clients can and do (the Java tests do) match on it.

## 7. Security

- HTTP Basic, users from the `users`/`roles` tables (JDBC `UserDetailsService`), BCrypt password check.
- Missing/wrong credentials, disabled user → **401**, empty body, `WWW-Authenticate: Basic realm="Realm"`. Applies to every path including unknown ones.
- Authenticated but wrong role → `AuthorizationDeniedException` falls into the generic handler → **500 ProblemDetail** (not 403).
- `POST /api/users` stores the password **verbatim** (not hashed) and echoes it in the response, so users created through the API cannot log in unless the caller sends a pre-computed BCrypt hash.

## 8. Behaviours found while probing (to be preserved, then fixed after cutover)

These are pre-existing Java behaviours. The migration principle (strangler fig) is: *move first, fix later* — the Go
service reproduces them so clients see no change, and each is listed as a follow-up.

| # | Behaviour | Where |
|---|---|---|
| 1 | Wrong role returns 500 instead of 403 | security + `ExceptionControllerAdvice` |
| 2 | Constraint violations return 404 | `ExceptionControllerAdvice` |
| 3 | API-created users get plaintext passwords (cannot log in); password echoed in response | `UserServiceImpl` |
| 4 | `POST /users` with an existing username overwrites it (201) | JPA `merge` |
| 5 | Deleting an owner cascades to its pets' **pet types** (`Pet.type cascade=ALL`): on H2 this deletes *every* pet of that type across all owners; on PostgreSQL the delete fails (404) whenever the type is shared | `Pet.java`, `Owner.java` |
| 6 | Visit without a date: H2 → 404 (NOT NULL); PostgreSQL → 201, and from then on every read of that pet returns 500 `NullPointerException` (visit sort) | `Pet.getVisits()` |
| 7 | Deleting a specialty in use: H2 → 204; PostgreSQL → 404 | `SpringDataSpecialtyRepositoryImpl` |
| 8 | `/api/oops` is in the contract but not implemented (500) | `openapi.yml` |
| 9 | `PUT /owners/{o}/pets/{p}` and `POST …/pets/{p}/visits` do not check the pet belongs to the owner | `OwnerRestController` |
| 10 | Unknown specialty names on vet create/update are silently dropped | `ClinicServiceImpl.findSpecialtiesByNameIn` |

## 9. What this means for the migration

- The **contract oracle** is the recorded Java behaviour, not the OpenAPI file alone (the two disagree, e.g. `/oops`, 403 vs 500).
- Because Java's own behaviour depends on the database profile (125/154 identical between H2 and PostgreSQL at Phase 0, 171/220 with the Phase 4 suite), parity must
  be measured **like-for-like**: Java on PostgreSQL vs Go on PostgreSQL with the same schema and seed scripts.
- Go has no equivalent of H2, so PostgreSQL is the natural shared database for a side-by-side (strangler) rollout.
