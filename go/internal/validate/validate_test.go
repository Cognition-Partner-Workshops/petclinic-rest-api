package validate

import (
	"errors"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

var namePattern = MustPattern(`^[\p{L}]+([ '-][\p{L}]+){0,2}$`)

func TestMessagesMatchBeanValidation(t *testing.T) {
	var v Validator
	v.NotNull("firstName", true)
	v.Size("lastName", ptr(""), 1, 30)
	v.Match("lastName", ptr(""), namePattern)
	v.Min("type.id", ptr(-1), 0)
	err := v.Err()
	var errs Errors
	if !errors.As(err, &errs) || len(errs) != 4 {
		t.Fatalf("want 4 errors, got %v", err)
	}
	want := []FieldError{
		{"firstName", "must not be null", "null"},
		{"lastName", "size must be between 1 and 30", ""},
		{"lastName", `must match "^[\p{L}]+([ '-][\p{L}]+){0,2}$"`, ""},
		{"type.id", "must be greater than or equal to 0", "-1"},
	}
	for i := range want {
		if errs[i] != want[i] {
			t.Errorf("error %d = %+v, want %+v", i, errs[i], want[i])
		}
	}
}

func TestNullValuesOnlyFailNotNull(t *testing.T) {
	var v Validator
	v.Size("a", nil, 1, 2)
	v.Match("a", nil, namePattern)
	v.Min("a", nil, 0)
	v.PetAge("a", nil, Today())
	v.NotNull("a", false)
	if v.Err() != nil {
		t.Fatal(v.Err())
	}
}

func TestSizeCountsUTF16Units(t *testing.T) {
	var v Validator
	v.Size("name", ptr("Zoë"), 1, 3)
	v.Size("emoji", ptr("😀"), 1, 1)
	var errs Errors
	if !errors.As(v.Err(), &errs) || len(errs) != 1 || errs[0].Field != "emoji" {
		t.Fatalf("got %v", v.Err())
	}
}

func TestPatternsAcceptUnicodeNames(t *testing.T) {
	for _, s := range []string{"José", "Anne-Marie", "O'Neil", "Jean Luc Paul"} {
		var v Validator
		v.Match("n", &s, namePattern)
		if v.Err() != nil {
			t.Errorf("%q rejected", s)
		}
	}
	for _, s := range []string{"J0hn", "a b c d", "-x", ""} {
		var v Validator
		v.Match("n", &s, namePattern)
		if v.Err() == nil {
			t.Errorf("%q accepted", s)
		}
	}
}

func TestPetAge(t *testing.T) {
	today := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"2026-03-02": "Birth date cannot be in the future",
		"1976-02-29": "Birth date cannot be older than 50 years",
		"1976-03-01": "",
		"2026-03-01": "",
	}
	for in, want := range cases {
		d, _ := time.Parse(time.DateOnly, in)
		var v Validator
		v.PetAge("birthDate", &d, today)
		var errs Errors
		got := ""
		if errors.As(v.Err(), &errs) {
			got = errs[0].Message
			if errs[0].Rejected != in {
				t.Errorf("%s: rejected value %q", in, errs[0].Rejected)
			}
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}

func TestMinusYearsClampsLeapDay(t *testing.T) {
	got := MinusYears(time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC), 1)
	if got.Format(time.DateOnly) != "2027-02-28" {
		t.Fatal(got)
	}
}
