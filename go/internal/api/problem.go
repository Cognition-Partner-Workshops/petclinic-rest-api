package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/apperr"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/model"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/validate"
)

// The ProblemDetail texts of ExceptionControllerAdvice.
const (
	detailUnexpected = "An unexpected error occurred while processing your request"
	detailIntegrity  = "The requested resource could not be processed due to a data constraint violation"
	detailInvalid    = "The request contains invalid or missing parameters"

	// unexpectedTitle is used for Go-only failures (database down, panics) that have no Java class name.
	unexpectedTitle = "InternalServerError"
)

type problem struct {
	Detail                 string              `json:"detail"`
	Instance               string              `json:"instance"`
	Status                 int                 `json:"status"`
	Title                  string              `json:"title"`
	Type                   string              `json:"type"`
	Timestamp              string              `json:"timestamp"`
	SchemaValidationErrors []validationMessage `json:"schemaValidationErrors"`
}

type validationMessage struct {
	Message        string `json:"message"`
	Field          string `json:"field"`
	DefaultMessage string `json:"defaultMessage"`
	RejectedValue  string `json:"rejectedValue"`
}

// writeError is the @ControllerAdvice: it turns any error into Java's status code and body.
func writeError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	if errors.Is(err, apperr.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var (
		verrs     validate.Errors
		integrity *db.IntegrityViolation
		failure   *apperr.Failure
	)
	p := problem{Status: http.StatusInternalServerError, Title: unexpectedTitle, Detail: detailUnexpected, SchemaValidationErrors: []validationMessage{}}
	switch {
	case errors.As(err, &verrs):
		p.Status, p.Title, p.Detail = http.StatusBadRequest, "MethodArgumentNotValidException", detailInvalid
		for _, fe := range verrs {
			p.SchemaValidationErrors = append(p.SchemaValidationErrors, validationMessage{
				Message:        "Field '" + fe.Field + "' " + fe.Message + " (rejected value: " + fe.Rejected + ")",
				Field:          fe.Field,
				DefaultMessage: fe.Message,
				RejectedValue:  fe.Rejected,
			})
		}
	case errors.As(err, &integrity):
		p.Status, p.Title, p.Detail = http.StatusNotFound, "DataIntegrityViolationException", detailIntegrity
		log.Warn("data integrity violation", "method", r.Method, "path", r.URL.Path, "error", err)
	case errors.Is(err, model.ErrNullVisitDate):
		p.Title = "NullPointerException"
	case errors.As(err, &failure):
		p.Title = failure.Title
		if failure.Title == "HttpMediaTypeNotSupportedException" {
			// Spring rejects the media type while picking a handler, before @CrossOrigin applies.
			for _, k := range []string{"Vary", "Access-Control-Allow-Origin", "Access-Control-Expose-Headers"} {
				w.Header().Del(k)
			}
		}
	}
	if p.Status == http.StatusInternalServerError {
		log.Error("unexpected error", "method", r.Method, "path", r.URL.Path, "title", p.Title, "error", err)
	}
	path, _, _ := strings.Cut(r.RequestURI, "?")
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	p.Instance = path
	p.Type = scheme + "://" + r.Host + path
	p.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	writeBody(w, p.Status, "application/problem+json", p)
}

// writeBody serialises like Jackson: no HTML escaping and no trailing newline.
func writeBody(w http.ResponseWriter, status int, contentType string, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	body := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func writeJSON(w http.ResponseWriter, status int, v any) { writeBody(w, status, "application/json", v) }

func writeCreated(w http.ResponseWriter, location string, v any) {
	if location != "" {
		w.Header().Set("Location", location)
	}
	writeJSON(w, http.StatusCreated, v)
}

// writeNoContentJSON is ResponseEntity<Dto>(dto, NO_CONTENT): Spring sets the JSON content type but sends no body.
func writeNoContentJSON(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}

func writeNoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }
