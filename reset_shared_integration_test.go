package lexlegis_test

import "testing"

// HK-4. The fixture asserts the order of the calls.
func TestResetShared(t *testing.T) {
	r := runFixture(t, "reset_shared")
	r.exit(t, 0)
	r.passed(t, "embedded", "own")
}
