package lexlegis_test

import (
	"strings"
	"testing"
)

// EX-11 and the behavior cases No verification and Late verification.
func TestVacuousChecks(t *testing.T) {
	r := runFixture(t, "vacuous_checks")
	r.exit(t, 1)
	r.failed(t, "no_verification", "vacuous", []string{"no check verified anything. Use c.Verify"})
	r.passed(t, "late_verification")
	commandGives(t, "vacuous_checks", "no_verification", 1, "failed", "vacuous")
	commandGives(t, "vacuous_checks", "late_verification", 0, "passed", "")
	// 500 search runs: no repeat and no candidate.
	for _, law := range []string{"no_verification", "both"} {
		if got := r.record(t, law); got.Runs != 500 || strings.Contains(got.Message, "did not repeat") {
			t.Errorf("law %s: %d runs, %q", law, got.Runs, got.Message)
		}
	}
	r.failed(t, "both", "vacuous", []string{`action "hidden": never available`, "no check verified anything"})
}
