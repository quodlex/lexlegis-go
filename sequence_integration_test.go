package lexlegis_test

import "testing"

// EX-3. The fixture asserts on the calls. A unit test in search_test.go checks
// the equal chance of each available action.
func TestSequences(t *testing.T) {
	r := runFixture(t, "sequence")
	r.exit(t, 0)
	r.passed(t, "sequence", "stuck")
}
