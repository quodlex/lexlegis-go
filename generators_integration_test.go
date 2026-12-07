package lexlegis_test

import "testing"

// EX-1. The fixture asserts on each value. LA-2 tests wrong declarations.
func TestGenerators(t *testing.T) {
	r := runFixture(t, "generators")
	r.exit(t, 0)
	r.passed(t, "generators")
}
