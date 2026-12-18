package service_test

import (
	"reflect"
	"testing"
	"time"
)

func assertEqual[T any](t *testing.T, name string, want, got T) {
	t.Helper()
	if reflect.DeepEqual(want, got) == false {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
}

func assertNotEmpty(t *testing.T, name, got string) {
	t.Helper()
	if got == "" {
		t.Fatalf("%s is empty", name)
	}
}

func assertNil(t *testing.T, name string, v any) {
	t.Helper()
	if isNil(v) == false {
		t.Fatalf("%s expected nil, got %#v", name, v)
	}
}

func assertTrue(t *testing.T, name string, v bool) {
	t.Helper()
	if v == false {
		t.Fatalf("%s expected true, got false", name)
	}
}

func assertFalse(t *testing.T, name string, v bool) {
	t.Helper()
	if v == true {
		t.Fatalf("%s expected false, got true", name)
	}
}

func assertNotZero[T any](t *testing.T, name string, got T) {
	t.Helper()
	if reflect.ValueOf(&got).Elem().IsZero() == true {
		t.Errorf("%s: expected non-zero value, got zero value (%#v)", name, got)
	}
}

func isNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Map, reflect.Slice, reflect.Chan, reflect.Func, reflect.Interface:
		return rv.IsNil()
	}
	return false
}

func assertWithin(t *testing.T, name string, want, got time.Time, delta time.Duration) {
	t.Helper()
	diff := got.Sub(want)
	if diff < -delta || diff > delta {
		t.Fatalf("%s = %v, want %v (+/- %v)", name, got, want, delta)
	}
}

// assertSetByCall fails unless got was set by the call under test: not before
// startAt, which the test takes right before the call.
func assertSetByCall(t *testing.T, name string, startAt, got time.Time) {
	t.Helper()
	// PostgreSQL stores microseconds, so a time written right at startAt can
	// round to just below a nanosecond startAt.
	earliest := startAt.Truncate(time.Microsecond)
	if got.Before(earliest) == true {
		t.Fatalf("%s = %v, want set by the call (not before %v)", name, got, earliest)
	}
}

// assertPtrSetByCall is assertSetByCall for a nullable column.
func assertPtrSetByCall(t *testing.T, name string, startAt time.Time, got *time.Time) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s is NULL, want set by the call", name)
	}
	assertSetByCall(t, name, startAt, *got)
}

// insertedRows returns the rows of after whose key is not in before: the rows
// the call inserted.
func insertedRows[K comparable, V any](before, after map[K]V) []V {
	var rows []V
	for key, row := range after {
		if _, ok := before[key]; ok == false {
			rows = append(rows, row)
		}
	}
	return rows
}
