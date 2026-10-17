// Package apperr defines the API's machine-readable error codes.
//
// Every error the API returns carries a code from this catalog
// ("<module>.<reason>" or "common.<reason>"). Each code has an HTTP status
// and an English/Turkish message template; templates may reference detail
// keys as {key}. The catalog is exported to the frontend with
// `make errcodes` (cmd/errcodes), so translations live in one place.
package apperr

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Def is one catalog entry.
type Def struct {
	Code   string
	Status int
	EN     string
	TR     string
}

var (
	mu       sync.RWMutex
	registry = map[string]Def{}
)

// Error is an API error: a catalog code plus optional details.
// errors.Is matches by code, so a sentinel still matches after With().
type Error struct {
	Def
	Details map[string]any
}

// Define registers a code and returns its sentinel error. It panics on a
// duplicate code so collisions surface at startup and in tests.
func Define(code string, status int, en, tr string) *Error {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := registry[code]; ok {
		panic("apperr: duplicate code " + code)
	}
	d := Def{Code: code, Status: status, EN: en, TR: tr}
	registry[code] = d
	return &Error{Def: d}
}

// Catalog returns every registered code sorted by code.
func Catalog() []Def {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Def, 0, len(registry))
	for _, d := range registry {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// Error renders the English message, so existing err.Error() output and logs stay readable.
func (e *Error) Error() string { return render(e.EN, e.Details) }

// Is matches an *Error with the same code; if the target carries details
// (e.g. Required.Field("name")), those must match too.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok || t.Code != e.Code {
		return false
	}
	for k, v := range t.Details {
		if fmt.Sprint(e.Details[k]) != fmt.Sprint(v) {
			return false
		}
	}
	return true
}

// With returns a copy carrying an extra detail (e.g. With("field", "name")).
func (e *Error) With(key string, value any) *Error {
	details := make(map[string]any, len(e.Details)+1)
	for k, v := range e.Details {
		details[k] = v
	}
	details[key] = value
	return &Error{Def: e.Def, Details: details}
}

// Field is shorthand for With("field", name).
func (e *Error) Field(name string) *Error { return e.With("field", name) }

// From extracts the *Error from err's chain.
func From(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

func render(tmpl string, details map[string]any) string {
	if len(details) == 0 || !strings.Contains(tmpl, "{") {
		return tmpl
	}
	pairs := make([]string, 0, len(details)*2)
	for k, v := range details {
		pairs = append(pairs, "{"+k+"}", fmt.Sprint(v))
	}
	return strings.NewReplacer(pairs...).Replace(tmpl)
}
