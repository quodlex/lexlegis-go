package lexlegis_test

import "testing"

// EX-2. A unit test in internal/draw checks that zero counts once.
func TestSpecialValues(t *testing.T) {
	r := runFixture(t, "special_values")
	r.exit(t, 0)
	r.passed(t, "wide", "without_zero", "zero_bound")
}
