// Package validate reproduces the Bean Validation constraints of the generated Java DTOs, with the
// same default messages and rejected-value rendering.
package validate

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"
)

// FieldError is one violated constraint, as reported in ProblemDetail.schemaValidationErrors.
type FieldError struct {
	Field    string
	Message  string
	Rejected string
}

// Errors is a non-empty list of violations.
type Errors []FieldError

func (e Errors) Error() string {
	parts := make([]string, len(e))
	for i, fe := range e {
		parts[i] = fe.Field + " " + fe.Message
	}
	return "validation failed: " + strings.Join(parts, "; ")
}

// Pattern is a compiled regular expression plus the source text Java prints in its message.
type Pattern struct {
	Source string
	re     *regexp.Regexp
}

func MustPattern(src string) Pattern { return Pattern{Source: src, re: regexp.MustCompile(src)} }

// Validator collects violations; the zero value is ready to use.
type Validator struct{ errs Errors }

func (v *Validator) add(field, msg, rejected string) {
	v.errs = append(v.errs, FieldError{Field: field, Message: msg, Rejected: rejected})
}

// Err returns the collected violations, or nil.
func (v *Validator) Err() error {
	if len(v.errs) == 0 {
		return nil
	}
	return v.errs
}

// NotNull is @NotNull.
func (v *Validator) NotNull(field string, isNull bool) {
	if isNull {
		v.add(field, "must not be null", "null")
	}
}

// Size is @Size on a string; length is counted in UTF-16 code units like java.lang.String.length().
func (v *Validator) Size(field string, s *string, min, max int) {
	if s == nil {
		return
	}
	if n := len(utf16.Encode([]rune(*s))); n < min || n > max {
		v.add(field, fmt.Sprintf("size must be between %d and %d", min, max), *s)
	}
}

// Match is @Pattern.
func (v *Validator) Match(field string, s *string, p Pattern) {
	if s != nil && !p.re.MatchString(*s) {
		v.add(field, `must match "`+p.Source+`"`, *s)
	}
}

// Min is @Min on an Integer.
func (v *Validator) Min(field string, n *int, min int) {
	if n != nil && *n < min {
		v.add(field, fmt.Sprintf("must be greater than or equal to %d", min), fmt.Sprint(*n))
	}
}

// PetAge is the custom @PetAgeValidation: no future dates and nothing older than 50 years.
func (v *Validator) PetAge(field string, d *time.Time, today time.Time) {
	if d == nil {
		return
	}
	rejected := d.Format(time.DateOnly)
	switch {
	case d.After(today):
		v.add(field, "Birth date cannot be in the future", rejected)
	case d.Before(MinusYears(today, 50)):
		v.add(field, "Birth date cannot be older than 50 years", rejected)
	}
}

// Today returns the current local date at midnight UTC, the representation used for all dates.
func Today() time.Time {
	y, m, d := time.Now().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// MinusYears mirrors LocalDate.minusYears: 29 February becomes 28 February instead of rolling over.
func MinusYears(t time.Time, years int) time.Time {
	y, m, d := t.Date()
	y -= years
	if last := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day(); d > last {
		d = last
	}
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
