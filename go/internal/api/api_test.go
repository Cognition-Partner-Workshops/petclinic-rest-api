package api_test

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/api"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db/dbtest"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/service"
)

func newServer(t *testing.T, secure bool) *httptest.Server {
	pool := dbtest.New(t)
	srv := httptest.NewServer(api.NewRouter(api.Options{
		ContextPath:     "/petclinic",
		SecurityEnabled: secure,
		Clinic:          service.NewClinic(pool),
		Users:           service.NewUsers(pool),
		DB:              pool,
		Log:             slog.New(slog.NewTextHandler(io.Discard, nil)),
	}))
	t.Cleanup(srv.Close)
	return srv
}

type response struct {
	status int
	header http.Header
	body   map[string]any
	raw    string
}

func do(t *testing.T, srv *httptest.Server, method, path, body string, header ...string) response {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+"/petclinic"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	out := response{status: resp.StatusCode, header: resp.Header, raw: string(raw)}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func basic(user, pw string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pw))
}

func TestCRUDRoundTrip(t *testing.T) {
	srv := newServer(t, false)
	created := do(t, srv, "POST", "/api/owners", `{"firstName":"Ann","lastName":"Lee","address":"1 Main","city":"X","telephone":"5551234567"}`)
	if created.status != 201 || created.header.Get("Location") != "/api/owners/11" || created.raw != `{"firstName":"Ann","lastName":"Lee","address":"1 Main","city":"X","telephone":"5551234567","pets":[],"id":11}` {
		t.Fatalf("create: %d %s %s", created.status, created.header.Get("Location"), created.raw)
	}
	updated := do(t, srv, "PUT", "/api/owners/11", `{"firstName":"Ann","lastName":"Lee","address":"2 Main","city":"X","telephone":"5551234567"}`)
	if updated.status != 204 || updated.header.Get("Content-Type") != "application/json" || updated.raw != "" {
		t.Fatalf("update: %d %q %q", updated.status, updated.header.Get("Content-Type"), updated.raw)
	}
	if got := do(t, srv, "GET", "/api/owners/11", ""); got.body["address"] != "2 Main" {
		t.Fatalf("get: %s", got.raw)
	}
	if got := do(t, srv, "DELETE", "/api/owners/11", ""); got.status != 204 || got.header.Get("Content-Type") != "" {
		t.Fatalf("delete: %d", got.status)
	}
	if got := do(t, srv, "GET", "/api/owners/11", ""); got.status != 404 || got.raw != "" {
		t.Fatalf("get after delete: %d %q", got.status, got.raw)
	}
}

func TestValidationProblemDetail(t *testing.T) {
	srv := newServer(t, false)
	got := do(t, srv, "POST", "/api/pettypes", `{"name":""}`)
	if got.status != 400 || got.header.Get("Content-Type") != "application/problem+json" {
		t.Fatalf("%d %s", got.status, got.header.Get("Content-Type"))
	}
	if got.body["title"] != "MethodArgumentNotValidException" || got.body["instance"] != "/petclinic/api/pettypes" ||
		got.body["type"] != srv.URL+"/petclinic/api/pettypes" || got.body["detail"] != "The request contains invalid or missing parameters" {
		t.Fatalf("unexpected problem %s", got.raw)
	}
	errs := got.body["schemaValidationErrors"].([]any)
	first := errs[0].(map[string]any)
	if len(errs) != 1 || first["message"] != "Field 'name' size must be between 1 and 80 (rejected value: )" || first["field"] != "name" {
		t.Fatalf("unexpected errors %v", errs)
	}
	for _, key := range []string{"detail", "instance", "status", "title", "type", "timestamp", "schemaValidationErrors"} {
		if _, ok := got.body[key]; !ok {
			t.Errorf("missing %s", key)
		}
	}
}

func TestJavaErrorTitles(t *testing.T) {
	srv := newServer(t, false)
	cases := []struct {
		method, path, body, title string
		status                    int
		header                    []string
	}{
		{"GET", "/api/owners/abc", "", "MethodArgumentTypeMismatchException", 500, nil},
		{"GET", "/api/owners/-1", "", "ConstraintViolationException", 500, nil},
		{"GET", "/api/nope", "", "NoResourceFoundException", 500, nil},
		{"GET", "/api/oops", "", "NoResourceFoundException", 500, nil},
		{"PATCH", "/api/owners", "", "HttpRequestMethodNotSupportedException", 500, nil},
		{"POST", "/api/owners", "{bad", "HttpMessageNotReadableException", 500, nil},
		{"POST", "/api/owners", `{"a":1}`, "HttpMediaTypeNotSupportedException", 500, []string{"Content-Type", "text/plain"}},
		{"POST", "/api/owners/1/pets", `{"name":"Rex","birthDate":"2020-01-01","type":{"id":99,"name":"x"}}`, "DataIntegrityViolationException", 404, nil},
		{"POST", "/api/specialties", `{"id":99,"name":"x"}`, "ObjectOptimisticLockingFailureException", 500, nil},
		{"POST", "/api/users", `{"username":"x","password":"y","enabled":true,"roles":[]}`, "IllegalArgumentException", 500, nil},
		{"PUT", "/api/owners/1", `{"firstName":"G","lastName":"F","address":"a","city":"c","telephone":"123"}`, "TransactionSystemException", 500, nil},
	}
	for _, c := range cases {
		got := do(t, srv, c.method, c.path, c.body, c.header...)
		if got.status != c.status || got.body["title"] != c.title {
			t.Errorf("%s %s: got %d %v, want %d %s", c.method, c.path, got.status, got.body["title"], c.status, c.title)
		}
	}
}

func TestNullVisitDateBreaksPetReadsLikeJava(t *testing.T) {
	srv := newServer(t, false)
	if got := do(t, srv, "POST", "/api/owners/6/pets/7/visits", `{"description":"no date"}`); got.status != 201 || got.body["date"] != nil {
		t.Fatalf("add: %d %s", got.status, got.raw)
	}
	for _, path := range []string{"/api/pets/7", "/api/owners/6", "/api/owners", "/api/pets"} {
		if got := do(t, srv, "GET", path, ""); got.status != 500 || got.body["title"] != "NullPointerException" {
			t.Errorf("%s: %d %s", path, got.status, got.raw)
		}
	}
}

func TestBasicAuthAndRoles(t *testing.T) {
	srv := newServer(t, true)
	if got := do(t, srv, "GET", "/api/vets", ""); got.status != 401 || got.header.Get("WWW-Authenticate") != `Basic realm="Realm"` || got.raw != "" {
		t.Fatalf("anonymous: %d %q", got.status, got.raw)
	}
	if got := do(t, srv, "GET", "/api/vets", "", "Authorization", basic("admin", "wrong")); got.status != 401 {
		t.Fatalf("wrong password: %d", got.status)
	}
	if got := do(t, srv, "GET", "/api/nope", ""); got.status != 401 {
		t.Fatalf("auth must run before routing: %d", got.status)
	}
	admin := []string{"Authorization", basic("admin", "admin")}
	if got := do(t, srv, "GET", "/api/vets", "", admin...); got.status != 200 {
		t.Fatalf("admin: %d", got.status)
	}
	const pw = "$2a$10$9.K7vzaGAEyTLUt3reHWme1tXiaspQaIcEi9F91/qRzYtUXVrqVUe" // bcrypt("pw")
	if got := do(t, srv, "POST", "/api/users", `{"username":"owner","password":"`+pw+`","enabled":true,"roles":[{"name":"OWNER_ADMIN"}]}`, admin...); got.status != 201 {
		t.Fatalf("create user: %d %s", got.status, got.raw)
	}
	owner := []string{"Authorization", basic("owner", "pw")}
	if got := do(t, srv, "GET", "/api/owners/1", "", owner...); got.status != 200 {
		t.Fatalf("owner on owners: %d", got.status)
	}
	if got := do(t, srv, "GET", "/api/vets", "", owner...); got.status != 500 || got.body["title"] != "AuthorizationDeniedException" {
		t.Fatalf("owner on vets: %d %s", got.status, got.raw)
	}
	// Body validation runs before the role check, as in Spring.
	if got := do(t, srv, "POST", "/api/vets", `{}`, owner...); got.status != 400 {
		t.Fatalf("invalid body with wrong role: %d", got.status)
	}
}

func TestCORS(t *testing.T) {
	srv := newServer(t, false)
	got := do(t, srv, "GET", "/api/pettypes/1", "", "Origin", "http://example.com")
	if got.header.Get("Access-Control-Allow-Origin") != "*" || got.header.Get("Access-Control-Expose-Headers") != "errors, content-type" {
		t.Fatalf("simple: %v", got.header)
	}
	pre := do(t, srv, "OPTIONS", "/api/owners", "", "Origin", "http://example.com", "Access-Control-Request-Method", "POST")
	if pre.status != 200 || pre.header.Get("Access-Control-Allow-Methods") != "POST" ||
		strings.Join(pre.header.Values("Vary"), ", ") != "Origin, Access-Control-Request-Method, Access-Control-Request-Headers" ||
		pre.header.Get("Allow") != "GET, HEAD, POST, PUT, DELETE, OPTIONS, TRACE, PATCH" {
		t.Fatalf("preflight: %d %v", pre.status, pre.header)
	}
	// Spring answers preflights it has no CORS config for with 200 and Allow only.
	for _, c := range [][2]string{{"/api/owners", "PATCH"}, {"/api/nope", "GET"}, {"/actuator/health", "GET"}} {
		pre := do(t, srv, "OPTIONS", c[0], "", "Origin", "http://example.com", "Access-Control-Request-Method", c[1])
		if pre.status != 200 || pre.header.Get("Access-Control-Allow-Origin") != "" || pre.header.Get("Vary") != "" ||
			pre.header.Get("Allow") != "GET, HEAD, POST, PUT, DELETE, OPTIONS, TRACE, PATCH" {
			t.Fatalf("preflight %v: %d %v", c, pre.status, pre.header)
		}
	}
	if got := do(t, srv, "GET", "/api/nope", "", "Origin", "http://example.com"); got.header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unknown routes must not get CORS headers")
	}
	if got := do(t, srv, "POST", "/api/owners", `{}`, "Origin", "http://example.com", "Content-Type", "text/plain"); got.status != 500 ||
		got.header.Get("Access-Control-Allow-Origin") != "" || got.header.Get("Vary") != "" {
		t.Fatalf("unsupported media type must not get CORS headers: %d %v", got.status, got.header)
	}
}

func TestSecurityHeaders(t *testing.T) {
	for secure, frame := range map[bool]string{false: "SAMEORIGIN", true: "DENY"} {
		srv := newServer(t, secure)
		for _, path := range []string{"/api/pettypes", "/api/nope"} {
			got := do(t, srv, "GET", path, "")
			if got.header.Get("X-Frame-Options") != frame || got.header.Get("X-Content-Type-Options") != "nosniff" ||
				got.header.Get("Cache-Control") != "no-cache, no-store, max-age=0, must-revalidate" {
				t.Errorf("secure=%v %s: %v", secure, path, got.header)
			}
		}
	}
}

func TestHealth(t *testing.T) {
	srv := newServer(t, false)
	for accept, want := range map[string]string{
		"":                             "application/vnd.spring-boot.actuator.v3+json",
		"application/json":             "application/json",
		"application/json, text/plain": "application/json",
		"text/html,*/*;q=0.8":          "application/vnd.spring-boot.actuator.v3+json",
	} {
		got := do(t, srv, "GET", "/actuator/health", "", "Accept", accept)
		if got.status != 200 || got.header.Get("Content-Type") != want || got.raw != `{"groups":["liveness","readiness"],"status":"UP"}` {
			t.Errorf("Accept %q: %d %s %s", accept, got.status, got.header.Get("Content-Type"), got.raw)
		}
	}
	if got := do(t, srv, "GET", "/actuator/health", "", "Accept", "text/plain"); got.status != 500 || got.body["title"] != "HttpMediaTypeNotAcceptableException" {
		t.Errorf("text/plain: %d %s", got.status, got.raw)
	}
	if got := do(t, srv, "GET", "/actuator/health/liveness", ""); got.status != 200 || got.raw != `{"status":"UP"}` {
		t.Errorf("liveness: %d %s", got.status, got.raw)
	}
	if got := do(t, srv, "GET", "/actuator/health/nope", ""); got.status != 404 || got.raw != "" {
		t.Errorf("unknown group: %d %s", got.status, got.raw)
	}
}
