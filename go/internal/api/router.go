package api

import (
	"context"
	"encoding/base64"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/apperr"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/service"
)

type contextT = context.Context

type rolesKey struct{}

func rolesFrom(ctx context.Context) []string {
	roles, _ := ctx.Value(rolesKey{}).([]string)
	return roles
}

// Pinger reports database health for the actuator endpoint.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Options configures NewRouter.
type Options struct {
	ContextPath     string
	SecurityEnabled bool
	Clinic          *service.Clinic
	Users           *service.Users
	DB              Pinger
	Log             *slog.Logger
}

// NewRouter wires the middleware chain and all routes. Order mirrors Spring: the Basic-auth filter
// runs before routing, so unauthenticated requests get 401 even for unknown paths.
func NewRouter(opt Options) http.Handler {
	h := NewHandler(opt.Clinic, opt.Users, opt.Log, opt.SecurityEnabled)
	root := chi.NewRouter()
	root.Use(securityHeaders(opt.SecurityEnabled))
	root.Use(recoverer(opt.Log))
	if opt.SecurityEnabled {
		root.Use(basicAuth(opt.Users, opt.Log))
	}
	root.Use(preflight(root, opt.ContextPath+"/api/"))
	root.Use(middleware.GetHead)

	root.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, opt.Log, apperr.New("NoResourceFoundException"))
	})
	root.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.Header().Set("Allow", allowedMethods(root, r.URL.Path))
			w.WriteHeader(http.StatusOK)
			return
		}
		writeError(w, r, opt.Log, apperr.New("HttpRequestMethodNotSupportedException"))
	})

	mount := func(r chi.Router) {
		r.Get("/actuator/health", health(opt.DB, opt.Log, true))
		r.Get("/actuator/health/{group}", healthGroup(opt.DB, opt.Log))
		r.Route("/api", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(cors)
				routes(r, h)
			})
		})
	}
	if opt.ContextPath == "" {
		mount(root)
	} else {
		root.Route(opt.ContextPath, mount)
	}
	return root
}

func routes(r chi.Router, h *Handler) {
	r.Get("/owners", h.listOwners)
	r.Post("/owners", h.addOwner)
	r.Get("/owners/{ownerId}", h.getOwner)
	r.Put("/owners/{ownerId}", h.updateOwner)
	r.Delete("/owners/{ownerId}", h.deleteOwner)
	r.Post("/owners/{ownerId}/pets", h.addPetToOwner)
	r.Get("/owners/{ownerId}/pets/{petId}", h.getOwnersPet)
	r.Put("/owners/{ownerId}/pets/{petId}", h.updateOwnersPet)
	r.Post("/owners/{ownerId}/pets/{petId}/visits", h.addVisitToOwner)

	r.Get("/pets", h.listPets)
	r.Get("/pets/{petId}", h.getPet)
	r.Put("/pets/{petId}", h.updatePet)
	r.Delete("/pets/{petId}", h.deletePet)

	r.Get("/visits", h.listVisits)
	r.Post("/visits", h.addVisit)
	r.Get("/visits/{visitId}", h.getVisit)
	r.Put("/visits/{visitId}", h.updateVisit)
	r.Delete("/visits/{visitId}", h.deleteVisit)

	r.Get("/pettypes", h.listPetTypes)
	r.Post("/pettypes", h.addPetType)
	r.Get("/pettypes/{petTypeId}", h.getPetType)
	r.Put("/pettypes/{petTypeId}", h.updatePetType)
	r.Delete("/pettypes/{petTypeId}", h.deletePetType)

	r.Get("/specialties", h.listSpecialties)
	r.Post("/specialties", h.addSpecialty)
	r.Get("/specialties/{specialtyId}", h.getSpecialty)
	r.Put("/specialties/{specialtyId}", h.updateSpecialty)
	r.Delete("/specialties/{specialtyId}", h.deleteSpecialty)

	r.Get("/vets", h.listVets)
	r.Post("/vets", h.addVet)
	r.Get("/vets/{vetId}", h.getVet)
	r.Put("/vets/{vetId}", h.updateVet)
	r.Delete("/vets/{vetId}", h.deleteVet)

	r.Post("/users", h.addUser)
	// GET /api/oops is declared in openapi.yml but has no Java implementation (it answers
	// NoResourceFoundException), so it is deliberately not routed here either.
}

// securityHeaders adds the response headers Spring Security writes on every response. The
// security-disabled Java config relaxes X-Frame-Options to SAMEORIGIN.
func securityHeaders(securityEnabled bool) func(http.Handler) http.Handler {
	frameOptions := "SAMEORIGIN"
	if securityEnabled {
		frameOptions = "DENY"
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-XSS-Protection", "0")
			h.Set("Cache-Control", "no-cache, no-store, max-age=0, must-revalidate")
			h.Set("Pragma", "no-cache")
			h.Set("Expires", "0")
			h.Set("X-Frame-Options", frameOptions)
			next.ServeHTTP(w, r)
		})
	}
}

const actuatorV3 = "application/vnd.spring-boot.actuator.v3+json"

// health mirrors Spring Boot actuator: the root lists the liveness/readiness groups, and the body is
// served as the actuator media type unless the client asks for plain application/json.
func health(db Pinger, log *slog.Logger, root bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		contentType, ok := negotiateActuator(r.Header.Get("Accept"))
		if !ok {
			writeError(w, r, log, apperr.New("HttpMediaTypeNotAcceptableException"))
			return
		}
		body := map[string]any{"status": "UP"}
		code := http.StatusOK
		if err := db.Ping(r.Context()); err != nil {
			body["status"], code = "DOWN", http.StatusServiceUnavailable
		}
		if root {
			body["groups"] = []string{"liveness", "readiness"}
		}
		writeBody(w, code, contentType, body)
	}
}

func healthGroup(db Pinger, log *slog.Logger) http.HandlerFunc {
	group := health(db, log, false)
	return func(w http.ResponseWriter, r *http.Request) {
		switch chi.URLParam(r, "group") {
		case "liveness", "readiness":
			group(w, r)
		default:
			w.Header().Set("Content-Length", "0")
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

// negotiateActuator picks the response type the way Spring does for actuator endpoints: highest
// quality first, ties in listed order; wildcards resolve to the actuator media type.
func negotiateActuator(accept string) (string, bool) {
	if strings.TrimSpace(accept) == "" {
		return actuatorV3, true
	}
	type rangeQ struct {
		media string
		q     float64
	}
	var ranges []rangeQ
	for _, part := range strings.Split(accept, ",") {
		fields := strings.Split(part, ";")
		rq := rangeQ{media: strings.ToLower(strings.TrimSpace(fields[0])), q: 1}
		for _, f := range fields[1:] {
			if k, v, ok := strings.Cut(strings.TrimSpace(f), "="); ok && strings.TrimSpace(k) == "q" {
				if q, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
					rq.q = q
				}
			}
		}
		if rq.q > 0 {
			ranges = append(ranges, rq)
		}
	}
	sort.SliceStable(ranges, func(i, j int) bool { return ranges[i].q > ranges[j].q })
	for _, rq := range ranges {
		switch rq.media {
		case actuatorV3, "*/*", "application/*":
			return actuatorV3, true
		case "application/json":
			return "application/json", true
		}
	}
	return "", false
}

// basicAuth is Spring Security's httpBasic() + jdbcAuthentication(): any failure answers 401 with an
// empty body and the Basic challenge.
func basicAuth(users *service.Users, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			roles, ok := authenticate(r, users, log)
			if !ok {
				w.Header().Set("WWW-Authenticate", `Basic realm="Realm"`)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), rolesKey{}, roles)))
		})
	}
}

func authenticate(r *http.Request, users *service.Users, log *slog.Logger) ([]string, bool) {
	header := r.Header.Get("Authorization")
	if len(header) < 6 || !strings.EqualFold(header[:6], "Basic ") {
		return nil, false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(header[6:]))
	if err != nil {
		return nil, false
	}
	username, password, found := strings.Cut(string(decoded), ":")
	if !found {
		return nil, false
	}
	roles, ok, err := users.Authenticate(r.Context(), username, password)
	if err != nil {
		log.Error("authentication lookup failed", "error", err)
		return nil, false
	}
	return roles, ok
}

const exposedHeaders = "errors, content-type"

func isCORS(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin != "" && origin != "http://"+r.Host && origin != "https://"+r.Host
}

// cors is @CrossOrigin(exposedHeaders = "errors, content-type") on matched routes.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		w.Header().Add("Vary", "Access-Control-Request-Method")
		w.Header().Add("Vary", "Access-Control-Request-Headers")
		if isCORS(r) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Expose-Headers", exposedHeaders)
		}
		next.ServeHTTP(w, r)
	})
}

// preflightAllow is the Allow header Spring's DispatcherServlet writes on every preflight answer.
const preflightAllow = "GET, HEAD, POST, PUT, DELETE, OPTIONS, TRACE, PATCH"

// preflight answers CORS preflight requests like Spring: always 200, with CORS headers only when an
// @CrossOrigin route (everything under /api) accepts the requested method.
func preflight(root chi.Routes, corsPrefix string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			method := r.Header.Get("Access-Control-Request-Method")
			if r.Method != http.MethodOptions || method == "" || !isCORS(r) {
				next.ServeHTTP(w, r)
				return
			}
			hdr := w.Header()
			if strings.HasPrefix(r.URL.Path, corsPrefix) && root.Match(chi.NewRouteContext(), method, r.URL.Path) {
				hdr.Add("Vary", "Origin")
				hdr.Add("Vary", "Access-Control-Request-Method")
				hdr.Add("Vary", "Access-Control-Request-Headers")
				hdr.Set("Access-Control-Allow-Origin", "*")
				hdr.Set("Access-Control-Allow-Methods", method)
				if reqHeaders := r.Header.Get("Access-Control-Request-Headers"); reqHeaders != "" {
					hdr.Set("Access-Control-Allow-Headers", reqHeaders)
				}
				hdr.Set("Access-Control-Expose-Headers", exposedHeaders)
				hdr.Set("Access-Control-Max-Age", "1800")
			}
			hdr.Set("Allow", preflightAllow)
			hdr.Set("Content-Length", "0")
			w.WriteHeader(http.StatusOK)
		})
	}
}

func allowedMethods(root chi.Routes, path string) string {
	var allowed []string
	for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions} {
		if m == http.MethodOptions || root.Match(chi.NewRouteContext(), m, path) ||
			(m == http.MethodHead && root.Match(chi.NewRouteContext(), http.MethodGet, path)) {
			allowed = append(allowed, m)
		}
	}
	return strings.Join(allowed, ",")
}

func recoverer(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if p := recover(); p != nil {
					if p == http.ErrAbortHandler {
						panic(p)
					}
					writeError(w, r, log, apperr.New(unexpectedTitle))
					log.Error("panic", "value", p)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
