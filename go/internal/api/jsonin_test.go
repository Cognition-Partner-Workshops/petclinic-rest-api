package api

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/apperr"
)

func obj(t *testing.T, s string) object {
	t.Helper()
	var o object
	if err := json.Unmarshal([]byte(s), &o); err != nil {
		t.Fatal(err)
	}
	return o
}

func isNotReadable(err error) bool {
	var f *apperr.Failure
	return errors.As(err, &f) && f.Title == "HttpMessageNotReadableException"
}

func TestLenientScalarsLikeJackson(t *testing.T) {
	o := obj(t, `{"s1":"x","s2":12.50,"s3":true,"i1":2.7,"i2":"3","i3":"","b1":1,"b2":"false","n":null}`)
	for key, want := range map[string]string{"s1": "x", "s2": "12.50", "s3": "true"} {
		if got, err := o.text(key); err != nil || *got != want {
			t.Errorf("text(%s) = %v, %v", key, got, err)
		}
	}
	if got, _ := o.integer("i1"); *got != 2 {
		t.Errorf("2.7 -> %d", *got)
	}
	if got, _ := o.integer("i2"); *got != 3 {
		t.Errorf(`"3" -> %d`, *got)
	}
	if got, err := o.integer("i3"); got != nil || err != nil {
		t.Errorf(`"" -> %v %v`, got, err)
	}
	if got, _ := o.boolean("b1"); !*got {
		t.Error("1 -> false")
	}
	if got, _ := o.boolean("b2"); *got {
		t.Error(`"false" -> true`)
	}
	if got, err := o.text("missing"); got != nil || err != nil {
		t.Error("missing key should be null")
	}
}

func TestFieldNamesAreCaseSensitive(t *testing.T) {
	if got, _ := obj(t, `{"FIRSTNAME":"x"}`).text("firstName"); got != nil {
		t.Fatal("encoding/json style case-insensitive match leaked through")
	}
}

func TestRejectedShapes(t *testing.T) {
	o := obj(t, `{"s":{},"i":"abc","big":3000000000,"b":"yes","d":"2020-13-01"}`)
	if _, err := o.text("s"); !isNotReadable(err) {
		t.Error("object as string accepted")
	}
	if _, err := o.integer("i"); !isNotReadable(err) {
		t.Error(`"abc" as int accepted`)
	}
	if _, err := o.integer("big"); !isNotReadable(err) {
		t.Error("int32 overflow accepted")
	}
	if _, err := o.boolean("b"); !isNotReadable(err) {
		t.Error(`"yes" as boolean accepted`)
	}
	if _, err := o.date("d"); !isNotReadable(err) {
		t.Error("month 13 accepted")
	}
}

func TestDateForms(t *testing.T) {
	o := obj(t, `{"a":"2020-01-02","b":"2020-01-02T10:00:00","c":[2020,1,2],"d":"","e":"2020-01-02T23:30:00Z","f":18263}`)
	for _, k := range []string{"a", "b", "c", "e", "f"} {
		got, err := o.date(k)
		if err != nil || got.Format("2006-01-02") != "2020-01-02" {
			t.Errorf("%s -> %v %v", k, got, err)
		}
	}
	if got, err := o.date("d"); got != nil || err != nil {
		t.Error(`"" should be null`)
	}
}

func TestReadObject(t *testing.T) {
	for body, ok := range map[string]bool{
		`{"a":1}`:          true,
		` {"a":1}  `:       true,
		`{"a":1} trailing`: false,
		`null`:             false,
		`[]`:               false,
		``:                 false,
		`{"a":`:            false,
	} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		_, err := readObject(r)
		if (err == nil) != ok {
			t.Errorf("%q: err = %v", body, err)
		}
	}
}

func TestContentType(t *testing.T) {
	for ct, ok := range map[string]bool{"application/json": true, "application/json;charset=UTF-8": true, "APPLICATION/JSON": true, "": false, "text/plain": false} {
		r := httptest.NewRequest("POST", "/", nil)
		r.Header.Set("Content-Type", ct)
		if (checkJSONContentType(r) == nil) != ok {
			t.Errorf("%q", ct)
		}
	}
}
