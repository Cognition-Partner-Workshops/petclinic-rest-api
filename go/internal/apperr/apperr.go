// Package apperr holds the error values shared by the service and HTTP layers.
package apperr

import "errors"

// ErrNotFound means the requested resource does not exist; handlers answer 404 with an empty body.
var ErrNotFound = errors.New("not found")

// Failure is an error that Java reports as HTTP 500 with the given exception class name as the
// ProblemDetail title (for example "ConstraintViolationException").
type Failure struct {
	Title string
	Err   error
}

func New(title string) *Failure { return &Failure{Title: title} }

func Wrap(title string, err error) *Failure { return &Failure{Title: title, Err: err} }

func (f *Failure) Error() string {
	if f.Err != nil {
		return f.Title + ": " + f.Err.Error()
	}
	return f.Title
}

func (f *Failure) Unwrap() error { return f.Err }
