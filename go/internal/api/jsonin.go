package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/apperr"
)

// Request bodies are read field by field instead of with json.Unmarshal into structs, because
// Jackson (Java's JSON library) differs from encoding/json: field names are case-sensitive, numbers
// and booleans are accepted where strings are expected, "" means null, 2.7 becomes 2 for an integer,
// and trailing garbage after the JSON value is an error.

type object map[string]json.RawMessage

func notReadable(err error) error { return apperr.Wrap("HttpMessageNotReadableException", err) }

// checkJSONContentType reproduces Spring's consumes = "application/json" condition.
func checkJSONContentType(r *http.Request) error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return apperr.New("HttpMediaTypeNotSupportedException")
	}
	return nil
}

func readObject(r *http.Request) (object, error) {
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, 10<<20))
	if err != nil {
		return nil, notReadable(err)
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		return nil, notReadable(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, notReadable(errors.New("trailing data after JSON value"))
	}
	return asObject(raw)
}

func asObject(raw json.RawMessage) (object, error) {
	if kind(raw) != '{' {
		return nil, notReadable(errors.New("expected a JSON object"))
	}
	var o object
	if err := json.Unmarshal(raw, &o); err != nil {
		return nil, notReadable(err)
	}
	return o, nil
}

// kind returns '{', '[', '"', 't' (boolean), 'n' (null or absent) or '0' (number).
func kind(raw json.RawMessage) byte {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return 'n'
	}
	switch c := raw[0]; c {
	case '{', '[', '"', 'n':
		return c
	case 't', 'f':
		return 't'
	}
	return '0'
}

func (o object) text(key string) (*string, error) {
	raw := bytes.TrimSpace(o[key])
	switch kind(raw) {
	case 'n':
		return nil, nil
	case '"':
		var s string
		err := json.Unmarshal(raw, &s)
		return &s, err
	case 't', '0':
		s := string(raw)
		return &s, nil
	}
	return nil, notReadable(fmt.Errorf("%s: cannot read a string from %s", key, raw))
}

func (o object) integer(key string) (*int, error) {
	raw := bytes.TrimSpace(o[key])
	var s string
	switch kind(raw) {
	case 'n':
		return nil, nil
	case '0':
		s = string(raw)
	case '"':
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, notReadable(err)
		}
		if s = strings.TrimSpace(s); s == "" {
			return nil, nil
		}
	default:
		return nil, notReadable(fmt.Errorf("%s: cannot read an integer from %s", key, raw))
	}
	if n, err := strconv.ParseInt(s, 10, 32); err == nil {
		v := int(n)
		return &v, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || kind(raw) == '"' || f > math.MaxInt32 || f < math.MinInt32 {
		return nil, notReadable(fmt.Errorf("%s: %q is not an int32", key, s))
	}
	v := int(f)
	return &v, nil
}

func (o object) boolean(key string) (*bool, error) {
	raw := bytes.TrimSpace(o[key])
	var b bool
	switch kind(raw) {
	case 'n':
		return nil, nil
	case 't':
		b = raw[0] == 't'
		return &b, nil
	case '0':
		n, err := strconv.ParseInt(string(raw), 10, 64)
		if err != nil {
			return nil, notReadable(err)
		}
		b = n != 0
		return &b, nil
	case '"':
		var s string
		_ = json.Unmarshal(raw, &s)
		switch strings.TrimSpace(s) {
		case "":
			return nil, nil
		case "true", "True", "TRUE":
			b = true
			return &b, nil
		case "false", "False", "FALSE":
			return &b, nil
		}
	}
	return nil, notReadable(fmt.Errorf("%s: cannot read a boolean from %s", key, raw))
}

// date accepts what Jackson's LocalDateDeserializer accepts: "yyyy-MM-dd", an ISO date-time (the date
// part is kept), [y, m, d], an epoch-day number, or "" (null).
func (o object) date(key string) (*time.Time, error) {
	raw := bytes.TrimSpace(o[key])
	fail := func() (*time.Time, error) {
		return nil, notReadable(fmt.Errorf("%s: cannot read a date from %s", key, raw))
	}
	switch kind(raw) {
	case 'n':
		return nil, nil
	case '"':
		var s string
		_ = json.Unmarshal(raw, &s)
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, nil
		}
		if len(s) > 10 && s[10] == 'T' {
			if strings.HasSuffix(s, "Z") {
				t, err := time.Parse(time.RFC3339Nano, s)
				if err != nil {
					return fail()
				}
				return civil(t.UTC()), nil
			}
			for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04"} {
				if t, err := time.Parse(layout, s); err == nil {
					return civil(t), nil
				}
			}
			return fail()
		}
		t, err := time.Parse(time.DateOnly, s)
		if err != nil {
			return fail()
		}
		return &t, nil
	case '[':
		var parts []int
		if json.Unmarshal(raw, &parts) != nil || len(parts) != 3 {
			return fail()
		}
		t := time.Date(parts[0], time.Month(parts[1]), parts[2], 0, 0, 0, 0, time.UTC)
		if t.Year() != parts[0] || int(t.Month()) != parts[1] || t.Day() != parts[2] {
			return fail()
		}
		return &t, nil
	case '0':
		n, err := strconv.ParseInt(string(raw), 10, 64)
		if err != nil {
			return fail()
		}
		t := time.Unix(0, 0).UTC().AddDate(0, 0, int(n))
		return &t, nil
	}
	return fail()
}

func civil(t time.Time) *time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return &d
}

func (o object) object(key string) (object, error) {
	raw := o[key]
	if kind(raw) == 'n' {
		return nil, nil
	}
	return asObject(raw)
}

// objects reads an array of objects; null elements are kept as nil.
func (o object) objects(key string) ([]object, error) {
	raw := o[key]
	switch kind(raw) {
	case 'n':
		return nil, nil
	case '[':
	default:
		return nil, notReadable(fmt.Errorf("%s: expected an array", key))
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, notReadable(err)
	}
	out := make([]object, len(items))
	for i, item := range items {
		if kind(item) == 'n' {
			continue
		}
		obj, err := asObject(item)
		if err != nil {
			return nil, err
		}
		out[i] = obj
	}
	return out, nil
}
