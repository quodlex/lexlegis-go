package lexlegis_test

import "testing"

// EX-4. The fixture asserts the call order, with the hooks.
func TestSearch(t *testing.T) {
	r := runFixture(t, "search")
	r.exit(t, 1)
	// The first law also shows that the later laws run after a failure.
	r.passed(t, "defaults")
	r.failed(t, "after_setup", "check", []string{"value is -1"})
	r.failed(t, "short_break", "check", []string{"value is -1"}, "step", "step")
	r.holds(t, "after setup runs: 2", "short break runs: 4")
	if r.records["defaults"].Runs != 500 || r.records["short_break"].Runs != 4 {
		t.Error("runs", r.records["defaults"].Runs, r.records["short_break"].Runs)
	}
}
