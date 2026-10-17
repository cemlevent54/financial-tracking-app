package apperr

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestFieldRendersAndMatches(t *testing.T) {
	nameReq := Required.Field("name")
	if got := nameReq.Error(); got != "name is required" {
		t.Fatalf("Error() = %q", got)
	}
	wrapped := fmt.Errorf("create: %w", nameReq)
	if !errors.Is(wrapped, nameReq) {
		t.Fatal("wrapped sentinel must match")
	}
	if !errors.Is(wrapped, Required) {
		t.Fatal("must match the base code")
	}
	if errors.Is(wrapped, Required.Field("category_id")) {
		t.Fatal("different field must not match")
	}
	if errors.Is(wrapped, MustBePositive) {
		t.Fatal("different code must not match")
	}
}

func TestFrom(t *testing.T) {
	e, ok := From(fmt.Errorf("x: %w", InvalidDate.Field("due_date")))
	if !ok || e.Code != "common.invalid_date" || e.Details["field"] != "due_date" {
		t.Fatalf("From = %+v, %v", e, ok)
	}
	if _, ok := From(errors.New("plain")); ok {
		t.Fatal("plain error has no code")
	}
}

func TestWithDoesNotMutateSentinel(t *testing.T) {
	_ = OutOfRange.Field("month").With("min", 1)
	if len(OutOfRange.Details) != 0 {
		t.Fatal("sentinel details mutated")
	}
}

func TestDefinePanicsOnDuplicate(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	Define("common.internal", http.StatusInternalServerError, "x", "y")
}

func TestByStatus(t *testing.T) {
	cases := map[int]*Error{400: BadRequest, 404: NotFound, 418: BadRequest, 502: Upstream, 504: Internal}
	for status, want := range cases {
		if got := ByStatus(status); got != want {
			t.Errorf("ByStatus(%d) = %s, want %s", status, got.Code, want.Code)
		}
	}
}
