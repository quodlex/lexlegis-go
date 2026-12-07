package lexlegis_test

import "testing"

// LA-3. The fixture asserts that the promoted hooks ran for every run.
func TestLawState(t *testing.T) {
	r := runFixture(t, "law_state")
	r.exit(t, 0)
	r.passed(t, "shared_state")
}
