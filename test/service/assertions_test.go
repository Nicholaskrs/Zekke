package service_test

import (
	"reflect"
	"testing"
	"time"
)

func assertEqual[T any](t *testing.T, name string, want, got T) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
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
	if !isNil(v) {
		t.Fatalf("%s expected nil, got %#v", name, v)
	}
}

func assertTrue(t *testing.T, name string, v bool) {
	t.Helper()
	if !v {
		t.Fatalf("%s expected true, got false", name)
	}
}

func assertFalse(t *testing.T, name string, v bool) {
	t.Helper()
	if v {
		t.Fatalf("%s expected false, got true", name)
	}
}

func assertNotZero[T any](t *testing.T, name string, got T) {
	t.Helper()
	if reflect.ValueOf(&got).Elem().IsZero() {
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

// assertEventually polls got() until it equals want or timeout elapses, then
// asserts equality. Used for state that settles asynchronously, like the
// permission cache clearing after AssignPrivilegeToGroup.
func assertEventually[T any](t *testing.T, name string, want T, got func() T, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		g := got()
		if reflect.DeepEqual(want, g) || time.Now().After(deadline) {
			assertEqual(t, name, want, g)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func assertTimeAfter(t *testing.T, name string, want, got time.Time) {
	t.Helper()
	if !got.After(want) {
		t.Fatalf("%s = %v, want after %v", name, got, want)
	}
}

func assertWithin(t *testing.T, name string, want, got time.Time, delta time.Duration) {
	t.Helper()
	diff := got.Sub(want)
	if diff < -delta || diff > delta {
		t.Fatalf("%s = %v, want %v (+/- %v)", name, got, want, delta)
	}
}
