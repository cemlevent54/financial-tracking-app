// Package asof carries the date a write belongs to through the context.
// Requests never set it, so repositories use the database's current date; the
// demo seed sets it to replay past days through the same services.
package asof

import (
	"context"
	"time"
)

type key struct{}

// With returns a context whose operations happen on day.
func With(ctx context.Context, day time.Time) context.Context {
	return context.WithValue(ctx, key{}, day)
}

// Date returns the day set by With, or nil for "today". Pass it to SQL as
// COALESCE($n::date, CURRENT_DATE).
func Date(ctx context.Context) *time.Time {
	if day, ok := ctx.Value(key{}).(time.Time); ok {
		return &day
	}
	return nil
}
