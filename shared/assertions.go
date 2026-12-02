package shared

import (
	"testing"
)

// AssertEqual fails the test when expected != actual. Both sides must be the
// same type, so an int/int64 mismatch is a compile error instead of a silent failure.
func AssertEqual[T comparable](t *testing.T, expected, actual T) {
	t.Helper()
	if expected != actual {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}
